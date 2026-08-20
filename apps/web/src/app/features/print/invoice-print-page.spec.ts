import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { InvoiceApi } from '../invoices/data-access/invoice-api';
import { Invoice } from '../invoices/domain/invoice';
import { InvoicePrintPage } from './invoice-print-page';

describe('InvoicePrintPage', () => {
  let fixture: ComponentFixture<InvoicePrintPage>;

  async function render(status: Invoice['status']): Promise<void> {
    const invoice: Invoice = {
      id: 'invoice-id',
      number: 1,
      status,
      processingStatus: status === 'CLOSED' ? 'COMPLETED' : 'IDLE',
      items: [],
    };
    await TestBed.configureTestingModule({
      imports: [InvoicePrintPage],
      providers: [
        provideRouter([]),
        { provide: InvoiceApi, useValue: { get: () => of(invoice) } },
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { paramMap: convertToParamMap({ id: 'invoice-id' }) } },
        },
      ],
    }).compileComponents();
    fixture = TestBed.createComponent(InvoicePrintPage);
    fixture.detectChanges();
  }

  afterEach(() => TestBed.resetTestingModule());

  it('blocks printing while the invoice is open', async () => {
    await render('OPEN');

    expect(fixture.nativeElement.textContent).toContain('Finalize a nota antes de imprimir');
    expect(fixture.nativeElement.querySelector('[data-testid="print-document"]')).toBeNull();
  });

  it('releases printing for a closed invoice', async () => {
    await render('CLOSED');

    expect(fixture.nativeElement.querySelector('[data-testid="print-document"]')).not.toBeNull();
    expect(fixture.nativeElement.textContent).toContain('SEM VALOR FISCAL');
  });
});
