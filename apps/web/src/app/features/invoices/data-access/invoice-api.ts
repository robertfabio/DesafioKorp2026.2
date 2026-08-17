import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { Invoice } from '../domain/invoice';

@Injectable({ providedIn: 'root' })
export class InvoiceApi {
  private readonly http = inject(HttpClient);

  create(): Observable<Invoice> {
    return this.http.post<Invoice>('/api/billing/v1/invoices', null);
  }

  list(): Observable<readonly Invoice[]> {
    return this.http.get<readonly Invoice[]>('/api/billing/v1/invoices');
  }

  addItem(invoiceId: string, productId: string, quantity: number): Observable<Invoice> {
    return this.http.post<Invoice>(`/api/billing/v1/invoices/${invoiceId}/items`, {
      productId,
      quantity,
    });
  }
}
