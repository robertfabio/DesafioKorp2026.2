import {
  ChangeDetectionStrategy,
  Component,
  OnInit,
  computed,
  inject,
  signal,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import { InvoiceApi } from '../../data-access/invoice-api';
import { Invoice } from '../../domain/invoice';

@Component({
  selector: 'app-invoices-page',
  imports: [RouterLink],
  templateUrl: './invoices-page.html',
  styleUrl: './invoices-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InvoicesPage implements OnInit {
  private readonly invoiceApi = inject(InvoiceApi);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);
  protected readonly invoices = signal<readonly Invoice[]>([]);
  protected readonly page = signal(1);
  protected readonly pageSize = 20;
  protected readonly total = signal(0);
  protected readonly totalPages = computed(() =>
    Math.max(1, Math.ceil(this.total() / this.pageSize)),
  );

  ngOnInit(): void {
    this.loadInvoices();
  }

  protected loadInvoices(page = this.page()): void {
    this.loading.set(true);
    this.error.set(null);
    this.invoiceApi.list(page, this.pageSize).subscribe({
      next: (result) => {
        this.invoices.set(result.items);
        this.page.set(result.page);
        this.total.set(result.total);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(
          'Não foi possível carregar as notas. Verifique o sistema e tente novamente.',
        );
        this.loading.set(false);
      },
    });
  }

  protected previousPage(): void {
    if (this.page() > 1 && !this.loading()) {
      this.loadInvoices(this.page() - 1);
    }
  }

  protected nextPage(): void {
    if (this.page() < this.totalPages() && !this.loading()) {
      this.loadInvoices(this.page() + 1);
    }
  }
}
