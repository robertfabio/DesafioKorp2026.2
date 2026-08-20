import { DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  OnInit,
  signal,
} from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ProductApi } from '../../data-access/product-api';
import { Product, StockMovement } from '../../domain/product';

@Component({
  selector: 'app-product-detail-page',
  imports: [DatePipe, RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<section class="page">
    <a class="back-link" routerLink="/products">← Produtos</a>

    @if (product(); as item) {
      <header>
        <div>
          <span class="eyebrow">DETALHE DO PRODUTO</span>
          <h1>{{ item.code }}</h1>
          <p>{{ item.description }}</p>
        </div>
        <article class="balance-card" aria-label="Saldo disponível">
          <small>SALDO DISPONÍVEL</small>
          <strong>{{ item.balance }}</strong>
          <span>unidades</span>
        </article>
      </header>

      <section class="history" aria-labelledby="stock-history-title">
        <div class="history__heading">
          <div>
            <span class="eyebrow">RASTREABILIDADE</span>
            <h2 id="stock-history-title">Movimentações de estoque</h2>
          </div>
          @if (movementTotal() > 0) {
            <strong>
              {{ movementTotal() }} {{ movementTotal() === 1 ? 'movimento' : 'movimentos' }}
            </strong>
          }
        </div>

        @if (historyLoading() && movements().length === 0) {
          <p class="state" role="status">Carregando movimentações…</p>
        } @else if (historyError() && movements().length === 0) {
          <div class="state state--error" role="alert">
            <strong>Não foi possível carregar as movimentações.</strong>
            <p>O saldo do produto permanece disponível acima.</p>
            <button data-testid="retry-movements" type="button" (click)="retryHistory()">
              Tentar novamente
            </button>
          </div>
        } @else if (movements().length === 0) {
          <p class="state">Nenhuma movimentação registrada para este produto.</p>
        } @else {
          <ol class="timeline">
            @for (movement of movements(); track movement.id) {
              <li>
                <span
                  class="marker"
                  [class.marker--out]="movement.direction === 'OUT'"
                  aria-hidden="true"
                ></span>
                <article class="movement">
                  <div class="movement__description">
                    <span class="direction" [class.direction--out]="movement.direction === 'OUT'">
                      {{ movement.direction === 'IN' ? 'ENTRADA' : 'SAÍDA' }}
                    </span>
                    <h3>{{ movementLabel(movement) }}</h3>
                    <time [attr.datetime]="movement.occurredAt">
                      {{ movement.occurredAt | date: 'dd/MM/yyyy, HH:mm' : 'UTC' }} UTC
                    </time>
                    @if (movement.referenceId) {
                      <a class="reference" [routerLink]="['/invoices', movement.referenceId]">
                        Referência da nota: {{ movement.referenceId }}
                      </a>
                    }
                  </div>
                  <div class="movement__numbers">
                    <strong [class.negative]="movement.delta < 0">
                      {{ formatDelta(movement.delta) }}
                    </strong>
                    <span>Quantidade: {{ movement.quantity }}</span>
                    <span>Saldo após: {{ movement.balanceAfter }}</span>
                  </div>
                </article>
              </li>
            }
          </ol>

          @if (historyError()) {
            <p class="inline-error" role="alert">
              Não foi possível carregar movimentos anteriores.
            </p>
          }
          @if (hasMoreMovements()) {
            <button
              data-testid="load-more-movements"
              class="load-more"
              type="button"
              (click)="loadMoreMovements()"
              [disabled]="historyLoading()"
              [attr.aria-busy]="historyLoading()"
            >
              {{ historyLoading() ? 'Carregando…' : 'Carregar movimentos anteriores' }}
            </button>
          }
        }
      </section>
    } @else if (productError()) {
      <section class="product-error" role="alert">
        <strong>Produto não encontrado.</strong>
        <p>Volte ao catálogo para escolher outro item.</p>
      </section>
    } @else {
      <p class="loading" role="status">Carregando produto…</p>
    }
  </section>`,
  styles: [
    `
      .page {
        max-width: 1040px;
        padding: 48px 40px;
      }
      .back-link,
      .reference {
        color: var(--korp-navy-800);
        font-weight: 700;
        text-decoration: none;
      }
      header {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(220px, 0.34fr);
        gap: 28px;
        align-items: stretch;
        margin: 36px 0 24px;
      }
      header > div {
        padding: 24px 0;
      }
      .eyebrow {
        color: var(--korp-pink-600);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        margin: 6px 0;
        font-size: clamp(2.4rem, 7vw, 3.4rem);
        letter-spacing: -0.045em;
      }
      header p,
      .state p,
      .product-error p {
        margin: 4px 0 0;
        color: var(--text-700);
      }
      .balance-card {
        display: grid;
        align-content: center;
        min-height: 190px;
        padding: 28px;
        color: white;
        background: var(--korp-navy-900);
        clip-path: polygon(0 0, calc(100% - 18px) 0, 100% 18px, 100% 100%, 0 100%);
      }
      .balance-card small {
        color: #d9e6ec;
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.1em;
      }
      .balance-card strong {
        margin: 8px 0 0;
        font-size: 3.2rem;
        font-variant-numeric: tabular-nums;
      }
      .balance-card span {
        color: #d9e6ec;
      }
      .history {
        border: 1px solid var(--border);
        background: white;
      }
      .history__heading {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 20px;
        padding: 26px 30px;
        border-bottom: 1px solid var(--border);
      }
      h2,
      h3 {
        margin: 4px 0 0;
      }
      .history__heading > strong {
        color: var(--text-500);
        font-size: 0.75rem;
      }
      .timeline {
        margin: 0;
        padding: 8px 30px;
        list-style: none;
      }
      .timeline li {
        position: relative;
        display: grid;
        grid-template-columns: 18px minmax(0, 1fr);
        gap: 14px;
      }
      .timeline li:not(:last-child)::before {
        position: absolute;
        top: 36px;
        bottom: -12px;
        left: 8px;
        width: 2px;
        background: var(--border);
        content: '';
      }
      .marker {
        z-index: 1;
        width: 18px;
        height: 18px;
        margin-top: 29px;
        border: 4px solid #d8efe5;
        border-radius: 50%;
        background: var(--success-600);
      }
      .marker--out {
        border-color: #f8dbe3;
        background: var(--korp-pink-600);
      }
      .movement {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 24px;
        padding: 22px 0;
        border-bottom: 1px solid var(--border);
      }
      .timeline li:last-child .movement {
        border-bottom: 0;
      }
      .direction {
        color: var(--success-600);
        font-size: 0.65rem;
        font-weight: 800;
        letter-spacing: 0.1em;
      }
      .direction--out,
      .negative,
      .inline-error {
        color: var(--danger-600);
      }
      time,
      .reference,
      .movement__numbers span {
        display: block;
        margin-top: 6px;
        color: var(--text-700);
        font-size: 0.78rem;
      }
      .reference {
        overflow-wrap: anywhere;
        text-decoration: underline;
        text-underline-offset: 3px;
      }
      .movement__numbers {
        flex: 0 0 auto;
        text-align: right;
        font-variant-numeric: tabular-nums;
      }
      .movement__numbers strong {
        display: block;
        color: var(--success-600);
        font-size: 1.5rem;
      }
      .movement__numbers strong.negative {
        color: var(--danger-600);
      }
      .state,
      .product-error {
        margin: 0;
        padding: 38px 30px;
      }
      .state {
        text-align: center;
      }
      .state--error,
      .product-error {
        border: 1px solid #e1a1ad;
        background: #fff3f5;
        text-align: left;
      }
      .state button,
      .load-more {
        min-height: 42px;
        margin-top: 16px;
        padding: 10px 16px;
        border: 1px solid var(--korp-navy-800);
        border-radius: 7px;
        color: var(--korp-navy-800);
        font-weight: 800;
        background: white;
        cursor: pointer;
      }
      .load-more {
        display: block;
        margin: 12px auto 26px;
      }
      .load-more:disabled {
        cursor: wait;
        opacity: 0.65;
      }
      .inline-error {
        margin: 8px 30px;
        font-size: 0.82rem;
        text-align: center;
      }
      .loading {
        margin-top: 40px;
        color: var(--text-700);
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        header {
          grid-template-columns: 1fr;
        }
        .balance-card {
          min-height: auto;
        }
        .history__heading,
        .movement {
          align-items: flex-start;
          flex-direction: column;
        }
        .history__heading > strong {
          align-self: flex-start;
        }
        .timeline {
          padding: 8px 18px;
        }
        .movement__numbers {
          width: 100%;
          padding-top: 12px;
          border-top: 1px dashed var(--border);
          text-align: left;
        }
      }
    `,
  ],
})
export class ProductDetailPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(ProductApi);
  private readonly pageSize = 20;
  private productID = '';

  protected readonly product = signal<Product | null>(null);
  protected readonly productError = signal(false);
  protected readonly movements = signal<readonly StockMovement[]>([]);
  protected readonly movementPage = signal(0);
  protected readonly movementTotal = signal(0);
  protected readonly historyLoading = signal(false);
  protected readonly historyError = signal(false);
  protected readonly hasMoreMovements = computed(
    () => this.movements().length < this.movementTotal(),
  );

  ngOnInit(): void {
    this.productID = this.route.snapshot.paramMap.get('id') ?? '';
    if (!this.productID) {
      this.productError.set(true);
      this.historyError.set(true);
      return;
    }

    this.api.get(this.productID).subscribe({
      next: (product) => this.product.set(product),
      error: () => this.productError.set(true),
    });
    this.loadMovementPage(1);
  }

  protected loadMoreMovements(): void {
    if (!this.hasMoreMovements() || this.historyLoading()) return;
    this.loadMovementPage(this.movementPage() + 1);
  }

  protected retryHistory(): void {
    if (this.historyLoading()) return;
    const page = this.movements().length === 0 ? 1 : this.movementPage() + 1;
    this.loadMovementPage(page);
  }

  protected movementLabel(movement: StockMovement): string {
    return movement.type === 'INITIAL' ? 'Saldo inicial' : 'Baixa por nota';
  }

  protected formatDelta(delta: number): string {
    return delta < 0 ? `−${Math.abs(delta)}` : `+${delta}`;
  }

  private loadMovementPage(page: number): void {
    this.historyLoading.set(true);
    this.historyError.set(false);
    this.api
      .listMovements(this.productID, page, this.pageSize)
      .pipe(finalize(() => this.historyLoading.set(false)))
      .subscribe({
        next: (result) => {
          this.movements.update((current) =>
            page === 1 ? result.items : [...current, ...result.items],
          );
          this.movementPage.set(result.page);
          this.movementTotal.set(result.total);
        },
        error: () => this.historyError.set(true),
      });
  }
}
