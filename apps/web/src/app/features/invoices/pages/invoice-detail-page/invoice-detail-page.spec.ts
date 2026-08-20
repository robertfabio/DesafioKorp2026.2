import { HttpErrorResponse } from '@angular/common/http';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { Subject, of, throwError } from 'rxjs';
import { InvoiceApi } from '../../data-access/invoice-api';
import { Invoice } from '../../domain/invoice';
import { InvoiceDetailPage } from './invoice-detail-page';

const openInvoice: Invoice = {
  id: 'invoice-id',
  number: 1,
  status: 'OPEN',
  processingStatus: 'IDLE',
  items: [
    {
      productId: 'product-id',
      productCode: 'PROD-001',
      description: 'Produto de teste',
      quantity: 2,
    },
  ],
};

describe('InvoiceDetailPage', () => {
  let fixture: ComponentFixture<InvoiceDetailPage>;
  let closeResult: Subject<Invoice>;
  let closeCalls: string[];

  beforeEach(async () => {
    closeResult = new Subject<Invoice>();
    closeCalls = [];
    await TestBed.configureTestingModule({
      imports: [InvoiceDetailPage],
      providers: [
        provideRouter([]),
        {
          provide: InvoiceApi,
          useValue: {
            get: () => of(openInvoice),
            close: (id: string) => {
              closeCalls.push(id);
              return closeResult.asObservable();
            },
          },
        },
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { paramMap: convertToParamMap({ id: 'invoice-id' }) } },
        },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(InvoiceDetailPage);
    fixture.detectChanges();
  });

  it('shows processing and only releases the document after closing', () => {
    const closeButton = fixture.nativeElement.querySelector('[data-testid="close-invoice"]');
    closeButton.click();
    fixture.detectChanges();

    expect(closeCalls).toEqual(['invoice-id']);
    expect(fixture.nativeElement.textContent).toContain('Processando fechamento');
    expect(fixture.nativeElement.querySelector('[data-testid="print-invoice"]')).toBeNull();

    closeResult.next({ ...openInvoice, status: 'CLOSED', processingStatus: 'COMPLETED' });
    closeResult.complete();
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Documento pronto para impressão');
    expect(fixture.nativeElement.querySelector('[data-testid="print-invoice"]')).not.toBeNull();
  });

  it('keeps retry available when Inventory is unavailable', async () => {
    TestBed.inject(InvoiceApi).close = () =>
      throwError(
        () =>
          new HttpErrorResponse({
            status: 503,
            error: { type: 'INVENTORY_UNAVAILABLE' },
          }),
      );

    fixture.nativeElement.querySelector('[data-testid="close-invoice"]').click();
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('A nota continua aberta');
    expect(fixture.nativeElement.querySelector('[data-testid="close-invoice"]')).not.toBeNull();
  });

  it('does not offer an immediate retry when stock is insufficient', () => {
    TestBed.inject(InvoiceApi).close = () =>
      throwError(
        () =>
          new HttpErrorResponse({
            status: 409,
            error: { type: 'INSUFFICIENT_STOCK', retryable: false },
          }),
      );

    fixture.nativeElement.querySelector('[data-testid="close-invoice"]').click();
    fixture.detectChanges();

    const closeButton: HTMLButtonElement = fixture.nativeElement.querySelector(
      '[data-testid="close-invoice"]',
    );
    expect(closeButton.disabled).toBe(true);
    expect(closeButton.textContent).toContain('Fechamento bloqueado');
    expect(fixture.nativeElement.textContent).toContain('Consultar estoque');
  });
});
