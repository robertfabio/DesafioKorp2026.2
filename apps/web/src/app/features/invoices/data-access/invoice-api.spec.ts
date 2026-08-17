import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { InvoiceApi } from './invoice-api';

describe('InvoiceApi', () => {
  let api: InvoiceApi;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [InvoiceApi, provideHttpClient(), provideHttpClientTesting()],
    });
    api = TestBed.inject(InvoiceApi);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('creates an invoice through the billing boundary', () => {
    const invoice = { id: 'invoice-id', number: 1, status: 'OPEN' as const, items: [] };

    api.create().subscribe((created) => expect(created).toEqual(invoice));

    const request = http.expectOne('/api/billing/v1/invoices');
    expect(request.request.method).toBe('POST');
    request.flush(invoice);
  });

  it('adds an item using only product identity and quantity', () => {
    api.addItem('invoice-id', 'product-id', 2).subscribe();

    const request = http.expectOne('/api/billing/v1/invoices/invoice-id/items');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({ productId: 'product-id', quantity: 2 });
    request.flush({ id: 'invoice-id', number: 1, status: 'OPEN', items: [] });
  });

  it('lists persisted invoices', () => {
    api.list().subscribe((invoices) => expect(invoices).toEqual([]));

    const request = http.expectOne('/api/billing/v1/invoices');
    expect(request.request.method).toBe('GET');
    request.flush([]);
  });
});
