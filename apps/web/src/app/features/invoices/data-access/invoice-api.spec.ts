import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Invoice } from '../domain/invoice';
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

    const request = http.expectOne((candidate) => candidate.url === '/api/billing/v1/invoices');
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

  it('lists a requested invoice page', () => {
    api.list(2, 25).subscribe((page) => expect(page.total).toBe(26));

    const request = http.expectOne((candidate) => candidate.url === '/api/billing/v1/invoices');
    expect(request.request.method).toBe('GET');
    expect(request.request.params.get('page')).toBe('2');
    expect(request.request.params.get('pageSize')).toBe('25');
    request.flush({ items: [], page: 2, pageSize: 25, total: 26 });
  });

  it('loads every page when a consumer explicitly requests the complete collection', () => {
    const invoice = {
      id: 'invoice-id',
      number: 1,
      status: 'OPEN' as const,
      processingStatus: 'IDLE' as const,
      items: [],
    };
    let result: readonly Invoice[] = [];

    api.listAll(2).subscribe((invoices) => (result = invoices));

    const firstRequest = http.expectOne(
      (request) => request.url === '/api/billing/v1/invoices' && request.params.get('page') === '1',
    );
    firstRequest.flush({
      items: [invoice, { ...invoice, id: 'invoice-2', number: 2 }],
      page: 1,
      pageSize: 2,
      total: 3,
    });

    const secondRequest = http.expectOne(
      (request) => request.url === '/api/billing/v1/invoices' && request.params.get('page') === '2',
    );
    secondRequest.flush({
      items: [{ ...invoice, id: 'invoice-3', number: 3 }],
      page: 2,
      pageSize: 2,
      total: 3,
    });

    expect(result.map((item) => item.id)).toEqual(['invoice-id', 'invoice-2', 'invoice-3']);
  });

  it('gets one persisted invoice by id', () => {
    api.get('invoice-id').subscribe((invoice) => expect(invoice.id).toBe('invoice-id'));

    const request = http.expectOne('/api/billing/v1/invoices/invoice-id');
    expect(request.request.method).toBe('GET');
    request.flush({
      id: 'invoice-id',
      number: 1,
      status: 'OPEN',
      processingStatus: 'IDLE',
      items: [],
    });
  });

  it('closes an invoice through the billing boundary', () => {
    api.close('invoice-id').subscribe();

    const request = http.expectOne('/api/billing/v1/invoices/invoice-id/close');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toBeNull();
    request.flush({
      id: 'invoice-id',
      number: 1,
      status: 'CLOSED',
      processingStatus: 'COMPLETED',
      items: [],
    });
  });
});
