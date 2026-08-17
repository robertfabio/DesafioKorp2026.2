import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ProductApi } from '../../../products/data-access/product-api';
import { Product } from '../../../products/domain/product';
import { InvoiceApi } from '../../data-access/invoice-api';
import { Invoice } from '../../domain/invoice';

@Component({
  selector: 'app-invoice-create-page',
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './invoice-create-page.html',
  styleUrl: './invoice-create-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InvoiceCreatePage implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly api = inject(InvoiceApi);
  private readonly productsApi = inject(ProductApi);
  private readonly router = inject(Router);
  protected readonly invoice = signal<Invoice | null>(null);
  protected readonly products = signal<readonly Product[]>([]);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly form = this.fb.nonNullable.group({
    productId: ['', Validators.required],
    quantity: [1, [Validators.required, Validators.min(1)]],
  });
  ngOnInit(): void {
    this.productsApi.list(1, 100).subscribe({
      next: (p) => this.products.set(p.items),
      error: () => this.error.set('Não foi possível carregar os produtos.'),
    });
  }
  protected start(): void {
    this.busy.set(true);
    this.api
      .create()
      .pipe(finalize(() => this.busy.set(false)))
      .subscribe({
        next: (i) => this.invoice.set(i),
        error: () => this.error.set('Não foi possível criar a nota.'),
      });
  }
  protected add(): void {
    const invoice = this.invoice();
    if (!invoice || this.form.invalid) return;
    const value = this.form.getRawValue();
    this.busy.set(true);
    this.api
      .addItem(invoice.id, value.productId, value.quantity)
      .pipe(finalize(() => this.busy.set(false)))
      .subscribe({
        next: (i) => {
          this.invoice.set(i);
          this.form.reset({ productId: '', quantity: 1 });
        },
        error: () => this.error.set('Não foi possível adicionar o item.'),
      });
  }
  protected finish(): void {
    const invoice = this.invoice();
    if (invoice) this.router.navigate(['/invoices', invoice.id]);
  }
}
