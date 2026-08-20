import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { InvoiceApi } from '../../data-access/invoice-api';
import { InvoicePage } from '../../domain/invoice';
import { InvoicesPage } from './invoices-page';

describe('InvoicesPage', () => {
  let fixture: ComponentFixture<InvoicesPage>;

  it('navigates through explicit invoice pages and exposes the persisted total', async () => {
    const requestedPages: number[] = [];
    const api = {
      list: (page = 1, pageSize = 20) => {
        requestedPages.push(page);
        const response: InvoicePage = {
          items: [
            {
              id: `invoice-${page}`,
              number: page,
              status: 'OPEN',
              processingStatus: 'IDLE',
              items: [],
            },
          ],
          page,
          pageSize,
          total: 21,
        };
        return of(response);
      },
    };
    await TestBed.configureTestingModule({
      imports: [InvoicesPage],
      providers: [provideRouter([]), { provide: InvoiceApi, useValue: api }],
    }).compileComponents();
    fixture = TestBed.createComponent(InvoicesPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('21 notas');
    expect(fixture.nativeElement.querySelector('[data-testid="previous-page"]').disabled).toBe(
      true,
    );

    fixture.nativeElement.querySelector('[data-testid="next-page"]').click();
    fixture.detectChanges();

    expect(requestedPages).toEqual([1, 2]);
    expect(fixture.nativeElement.textContent).toContain('Página 2 de 2');
    expect(fixture.nativeElement.querySelector('[data-testid="next-page"]').disabled).toBe(true);
  });
});
