import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { ProductApi } from '../../data-access/product-api';
import { Product } from '../../domain/product';

@Component({
  selector: 'app-product-detail-page',
  imports: [RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<section class="page">
    <a routerLink="/products">← Produtos</a>
    @if (product(); as p) {
      <span>DETALHE DO PRODUTO</span>
      <h1>{{ p.code }}</h1>
      <p>{{ p.description }}</p>
      <article>
        <small>SALDO DISPONÍVEL</small><strong>{{ p.balance }}</strong>
        <p>unidades</p>
      </article>
      <section class="history">
        <h2>Movimentações</h2>
        <p>O ledger será exibido quando o contrato de movimentos estiver disponível.</p>
      </section>
    } @else if (error()) {
      <p role="alert">Produto não encontrado.</p>
    } @else {
      <p>Carregando…</p>
    }
  </section>`,
  styles: [
    `
      .page {
        max-width: 900px;
        padding: 48px 40px;
      }
      .page > a {
        color: var(--korp-navy-800);
        font-weight: 700;
        text-decoration: none;
      }
      .page > span {
        display: block;
        margin-top: 40px;
        color: var(--korp-pink-500);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        font-size: 3rem;
        margin: 6px 0;
      }
      article,
      .history {
        margin-top: 28px;
        padding: 28px;
        border: 1px solid var(--border);
        background: #fff;
      }
      article strong {
        display: block;
        margin-top: 12px;
        font-size: 3rem;
      }
      .history p {
        color: var(--text-700);
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
      }
    `,
  ],
})
export class ProductDetailPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(ProductApi);
  protected readonly product = signal<Product | null>(null);
  protected readonly error = signal(false);
  ngOnInit(): void {
    this.api
      .get(this.route.snapshot.paramMap.get('id') ?? '')
      .subscribe({ next: (p) => this.product.set(p), error: () => this.error.set(true) });
  }
}
