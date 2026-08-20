import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of, throwError } from 'rxjs';
import { ProductApi } from '../../data-access/product-api';
import { Product, StockMovementPage } from '../../domain/product';
import { ProductDetailPage } from './product-detail-page';

const product: Product = {
  id: 'product-id',
  code: 'PROD-001',
  description: 'Produto de teste',
  balance: 3,
};

const history: StockMovementPage = {
  items: [
    {
      id: 'out-id',
      productId: 'product-id',
      type: 'OUT_INVOICE',
      direction: 'OUT',
      quantity: 2,
      delta: -2,
      balanceAfter: 3,
      referenceId: 'invoice-id',
      occurredAt: '2026-08-18T12:30:00Z',
    },
    {
      id: 'initial-id',
      productId: 'product-id',
      type: 'INITIAL',
      direction: 'IN',
      quantity: 5,
      delta: 5,
      balanceAfter: 5,
      referenceId: null,
      occurredAt: '2026-08-18T11:30:00Z',
    },
  ],
  page: 1,
  pageSize: 20,
  total: 2,
};

describe('ProductDetailPage', () => {
  let fixture: ComponentFixture<ProductDetailPage>;

  async function configure(api: Partial<ProductApi>): Promise<void> {
    await TestBed.configureTestingModule({
      imports: [ProductDetailPage],
      providers: [
        provideRouter([]),
        { provide: ProductApi, useValue: api },
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { paramMap: convertToParamMap({ id: 'product-id' }) } },
        },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(ProductDetailPage);
    fixture.detectChanges();
  }

  it('shows the real initial balance and invoice consumption ledger', async () => {
    await configure({ get: () => of(product), listMovements: () => of(history) });

    const content = fixture.nativeElement.textContent;
    expect(content).toContain('Saldo inicial');
    expect(content).toContain('Baixa por nota');
    expect(content).toContain('+5');
    expect(content).toContain('−2');
    expect(content).toContain('Saldo após: 3');
    expect(content).toContain('invoice-id');
    expect(fixture.nativeElement.querySelector('[data-testid="load-more-movements"]')).toBeNull();
  });

  it('keeps the product visible when only its history is unavailable', async () => {
    await configure({
      get: () => of(product),
      listMovements: () => throwError(() => new Error('inventory unavailable')),
    });

    expect(fixture.nativeElement.textContent).toContain('PROD-001');
    expect(fixture.nativeElement.textContent).toContain(
      'Não foi possível carregar as movimentações',
    );
    expect(fixture.nativeElement.querySelector('[data-testid="retry-movements"]')).not.toBeNull();
  });

  it('loads older movements without replacing the first page', async () => {
    const firstPage: StockMovementPage = { ...history, items: [history.items[0]], total: 2 };
    const secondPage: StockMovementPage = {
      ...history,
      items: [history.items[1]],
      page: 2,
      total: 2,
    };
    const requestedPages: number[] = [];
    await configure({
      get: () => of(product),
      listMovements: (_id: string, page = 1) => {
        requestedPages.push(page);
        return of(page === 1 ? firstPage : secondPage);
      },
    });

    fixture.nativeElement.querySelector('[data-testid="load-more-movements"]').click();
    fixture.detectChanges();

    expect(requestedPages).toEqual([1, 2]);
    expect(fixture.nativeElement.textContent).toContain('Baixa por nota');
    expect(fixture.nativeElement.textContent).toContain('Saldo inicial');
  });
});
