import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { CreateProductRequest, Product, ProductPage } from '../domain/product';

@Injectable({ providedIn: 'root' })
export class ProductApi {
  private readonly http = inject(HttpClient);

  create(request: CreateProductRequest): Observable<Product> {
    return this.http.post<Product>('/api/inventory/v1/products', request);
  }

  list(page = 1, pageSize = 20): Observable<ProductPage> {
    return this.http.get<ProductPage>('/api/inventory/v1/products', {
      params: { page, pageSize },
    });
  }

  get(id: string): Observable<Product> {
    return this.http.get<Product>(`/api/inventory/v1/products/${id}`);
  }
}
