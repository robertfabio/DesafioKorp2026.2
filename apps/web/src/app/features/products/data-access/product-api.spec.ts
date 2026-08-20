import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ProductApi } from './product-api';

describe('ProductApi', () => {
  let api: ProductApi;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [ProductApi, provideHttpClient(), provideHttpClientTesting()],
    });
    api = TestBed.inject(ProductApi);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('creates a product through the inventory boundary', () => {
    const input = { code: 'PROD-001', description: 'Produto', initialBalance: 10 };
    const output = { id: 'product-id', code: 'PROD-001', description: 'Produto', balance: 10 };

    api.create(input).subscribe((product) => expect(product).toEqual(output));

    const request = http.expectOne('/api/inventory/v1/products');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual(input);
    request.flush(output);
  });

  it('lists products through the inventory boundary', () => {
    api.list().subscribe((page) => expect(page.total).toBe(1));

    const request = http.expectOne((candidate) => candidate.url === '/api/inventory/v1/products');
    expect(request.request.method).toBe('GET');
    expect(request.request.params.get('page')).toBe('1');
    expect(request.request.params.get('pageSize')).toBe('20');
    request.flush({ items: [], page: 1, pageSize: 20, total: 1 });
  });

  it('lists a product stock ledger with safe pagination', () => {
    api.listMovements('product-id', 2, 25).subscribe((page) => expect(page.total).toBe(26));

    const request = http.expectOne(
      (candidate) => candidate.url === '/api/inventory/v1/products/product-id/movements',
    );
    expect(request.request.method).toBe('GET');
    expect(request.request.params.get('page')).toBe('2');
    expect(request.request.params.get('pageSize')).toBe('25');
    request.flush({ items: [], page: 2, pageSize: 25, total: 26 });
  });
});
