import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { finalize, forkJoin, of } from 'rxjs';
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
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  protected readonly invoice = signal<Invoice | null>(null);
  protected readonly products = signal<readonly Product[]>([]);
  protected readonly loading = signal(true);
  protected readonly busy = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly form = this.fb.nonNullable.group({
    productId: ['', Validators.required],
    quantity: [1, [Validators.required, Validators.min(1)]],
  });
  ngOnInit(): void {
    const draftID = this.route.snapshot.queryParamMap.get('resume');
    forkJoin({
      products: this.productsApi.list(1, 100),
      draft: draftID ? this.api.get(draftID) : of<Invoice | null>(null),
    })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: ({ products, draft }) => {
          this.products.set(products.items);
          if (!draftID) return;

          if (draft?.status === 'OPEN' && draft.processingStatus === 'IDLE') {
            this.invoice.set(draft);
            return;
          }
          this.error.set('Este rascunho não está disponível para edição.');
        },
        error: () => this.error.set('Não foi possível preparar a nota e os produtos.'),
      });
  }
  protected start(): void {
    if (this.busy()) return;
    this.busy.set(true);
    this.error.set(null);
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
    if (!invoice || this.busy()) return;
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const value = this.form.getRawValue();
    this.busy.set(true);
    this.error.set(null);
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
    if (invoice && !this.busy()) this.router.navigate(['/invoices', invoice.id]);
  }
}
