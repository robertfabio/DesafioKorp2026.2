import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import { InvoiceApi } from '../invoices/data-access/invoice-api';
import { Invoice } from '../invoices/domain/invoice';
import { ProductApi } from '../products/data-access/product-api';
import { Product } from '../products/domain/product';

@Component({
  selector: 'app-dashboard-page',
  imports: [RouterLink],
  templateUrl: './dashboard-page.html',
  styleUrl: './dashboard-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DashboardPage implements OnInit {
  private readonly productsApi = inject(ProductApi);
  private readonly invoicesApi = inject(InvoiceApi);
  protected readonly productCount = signal(0);
  protected readonly openInvoices = signal(0);
  protected readonly closedInvoices = signal(0);
  protected readonly recentInvoices = signal<readonly Invoice[]>([]);
  protected readonly lowStockProducts = signal<readonly Product[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal(false);

  ngOnInit(): void {
    forkJoin({
      products: this.productsApi.list(1, 100),
      invoices: this.invoicesApi.listAll(),
    }).subscribe({
      next: ({ products, invoices }) => {
        this.productCount.set(products.total);
        this.openInvoices.set(invoices.filter((invoice) => invoice.status === 'OPEN').length);
        this.closedInvoices.set(invoices.filter((invoice) => invoice.status === 'CLOSED').length);
        this.recentInvoices.set(
          [...invoices].sort((left, right) => right.number - left.number).slice(0, 5),
        );
        this.lowStockProducts.set(
          products.items.filter((product) => product.balance <= 5).slice(0, 4),
        );
        this.loading.set(false);
      },
      error: () => {
        this.error.set(true);
        this.loading.set(false);
      },
    });
  }
}
