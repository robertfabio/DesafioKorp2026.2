import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { ProductApi } from '../../../products/data-access/product-api';
import { InvoiceApi } from '../../data-access/invoice-api';
import { Invoice } from '../../domain/invoice';
import { InvoiceCreatePage } from './invoice-create-page';

const persistedDraft: Invoice = {
  id: 'draft-id',
  number: 7,
  status: 'OPEN',
  processingStatus: 'IDLE',
  items: [],
};

describe('InvoiceCreatePage', () => {
  it('resumes an editable persisted draft from the URL', async () => {
    let getCalls = 0;
    await TestBed.configureTestingModule({
      imports: [InvoiceCreatePage],
      providers: [
        provideRouter([]),
        {
          provide: ActivatedRoute,
          useValue: {
            snapshot: { queryParamMap: convertToParamMap({ resume: persistedDraft.id }) },
          },
        },
        {
          provide: InvoiceApi,
          useValue: {
            get: () => {
              getCalls++;
              return of(persistedDraft);
            },
          },
        },
        {
          provide: ProductApi,
          useValue: {
            list: () => of({ items: [], page: 1, pageSize: 100, total: 0 }),
          },
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(InvoiceCreatePage);
    fixture.detectChanges();

    expect(getCalls).toBe(1);
    expect(fixture.nativeElement.textContent).toContain('Nota #7');
    expect(fixture.nativeElement.textContent).toContain('Adicionar item');
  });
});
