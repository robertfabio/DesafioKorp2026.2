import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { ProductApi } from '../../../products/data-access/product-api';
import { Product } from '../../../products/domain/product';
import { InvoiceApi } from '../../data-access/invoice-api';
import { Invoice } from '../../domain/invoice';

@Component({
  selector: 'app-invoices-page',
  imports: [ReactiveFormsModule],
  templateUrl: './invoices-page.html',
  styleUrl: './invoices-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InvoicesPage implements OnInit {
  private readonly formBuilder = inject(FormBuilder);
  private readonly invoiceApi = inject(InvoiceApi);
  private readonly productApi = inject(ProductApi);
  protected readonly creating = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly invoices = signal<readonly Invoice[]>([]);
  protected readonly products = signal<readonly Product[]>([]);
  protected readonly selectedInvoiceId = signal<string | null>(null);
  protected readonly addingItem = signal(false);
  protected readonly itemForm = this.formBuilder.nonNullable.group({
    productId: ['', Validators.required],
    quantity: [1, [Validators.required, Validators.min(1)]],
  });

  ngOnInit(): void {
    this.productApi.list(1, 100).subscribe({
      next: (page) => this.products.set(page.items),
      error: () => this.error.set('Não foi possível carregar os produtos.'),
    });
    this.invoiceApi.list().subscribe({
      next: (invoices) => this.invoices.set(invoices),
      error: () => this.error.set('Não foi possível carregar as notas.'),
    });
  }

  protected createInvoice(): void {
    if (this.creating()) return;
    this.creating.set(true);
    this.error.set(null);
    this.invoiceApi
      .create()
      .pipe(finalize(() => this.creating.set(false)))
      .subscribe({
        next: (invoice) => {
          this.invoices.update((current) => [invoice, ...current]);
          this.selectedInvoiceId.set(invoice.id);
        },
        error: () => this.error.set('Não foi possível criar a nota.'),
      });
  }

  protected selectInvoice(invoiceId: string): void {
    this.selectedInvoiceId.set(invoiceId);
  }

  protected addItem(): void {
    const invoiceId = this.selectedInvoiceId();
    if (!invoiceId || this.itemForm.invalid || this.addingItem()) {
      this.itemForm.markAllAsTouched();
      return;
    }
    const value = this.itemForm.getRawValue();
    this.addingItem.set(true);
    this.error.set(null);
    this.invoiceApi
      .addItem(invoiceId, value.productId, value.quantity)
      .pipe(finalize(() => this.addingItem.set(false)))
      .subscribe({
        next: (updated) => {
          this.invoices.update((invoices) =>
            invoices.map((invoice) => (invoice.id === updated.id ? updated : invoice)),
          );
          this.itemForm.reset({ productId: '', quantity: 1 });
        },
        error: () => this.error.set('Não foi possível adicionar o produto à nota.'),
      });
  }
}
