import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ProductApi } from '../../data-access/product-api';
import { Product } from '../../domain/product';

@Component({
  selector: 'app-products-page',
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './products-page.html',
  styleUrl: './products-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProductsPage implements OnInit {
  private readonly formBuilder = inject(FormBuilder);
  private readonly productApi = inject(ProductApi);
  protected readonly saving = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly createdProduct = signal<Product | null>(null);
  protected readonly products = signal<readonly Product[]>([]);
  protected readonly loadingProducts = signal(true);
  protected readonly form = this.formBuilder.nonNullable.group({
    code: ['', [Validators.required, Validators.maxLength(64)]],
    description: ['', [Validators.required, Validators.maxLength(255)]],
    initialBalance: [0, [Validators.required, Validators.min(0)]],
  });

  ngOnInit(): void {
    this.loadProducts();
  }

  protected submit(): void {
    if (this.form.invalid || this.saving()) {
      this.form.markAllAsTouched();
      return;
    }
    this.saving.set(true);
    this.error.set(null);
    this.productApi
      .create(this.form.getRawValue())
      .pipe(finalize(() => this.saving.set(false)))
      .subscribe({
        next: (product) => {
          this.createdProduct.set(product);
          this.products.update((products) => [product, ...products]);
          this.form.reset({ code: '', description: '', initialBalance: 0 });
        },
        error: () => this.error.set('Não foi possível cadastrar o produto.'),
      });
  }

  private loadProducts(): void {
    this.loadingProducts.set(true);
    this.productApi
      .list()
      .pipe(finalize(() => this.loadingProducts.set(false)))
      .subscribe({
        next: (page) => this.products.set(page.items),
        error: () => this.error.set('Não foi possível carregar os produtos.'),
      });
  }
}
