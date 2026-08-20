import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { EMPTY, expand, Observable, reduce } from 'rxjs';
import { Invoice, InvoicePage } from '../domain/invoice';

@Injectable({ providedIn: 'root' })
export class InvoiceApi {
  private readonly http = inject(HttpClient);

  create(): Observable<Invoice> {
    return this.http.post<Invoice>('/api/billing/v1/invoices', null);
  }

  list(page = 1, pageSize = 20): Observable<InvoicePage> {
    return this.http.get<InvoicePage>('/api/billing/v1/invoices', {
      params: { page, pageSize },
    });
  }

  listAll(pageSize = 100): Observable<readonly Invoice[]> {
    return this.list(1, pageSize).pipe(
      expand((page) =>
        page.items.length > 0 && page.page * page.pageSize < page.total
          ? this.list(page.page + 1, pageSize)
          : EMPTY,
      ),
      reduce<InvoicePage, readonly Invoice[]>((invoices, page) => [...invoices, ...page.items], []),
    );
  }

  get(invoiceId: string): Observable<Invoice> {
    return this.http.get<Invoice>(`/api/billing/v1/invoices/${invoiceId}`);
  }

  addItem(invoiceId: string, productId: string, quantity: number): Observable<Invoice> {
    return this.http.post<Invoice>(`/api/billing/v1/invoices/${invoiceId}/items`, {
      productId,
      quantity,
    });
  }

  close(invoiceId: string): Observable<Invoice> {
    return this.http.post<Invoice>(`/api/billing/v1/invoices/${invoiceId}/close`, null);
  }
}
