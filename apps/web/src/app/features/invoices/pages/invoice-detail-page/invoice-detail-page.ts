import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { InvoiceApi } from '../../data-access/invoice-api';
import { Invoice } from '../../domain/invoice';

@Component({
  selector: 'app-invoice-detail-page',
  imports: [RouterLink],
  template: `<section class="page">
    <a routerLink="/invoices">← Notas fiscais</a>
    @if (invoice(); as item) {
      <header>
        <div>
          <span>DOCUMENTO DEMONSTRATIVO</span>
          <h1>Nota #{{ item.number }}</h1>
        </div>
        <b class="status" [class.status--closed]="item.status === 'CLOSED'">
          {{ item.status === 'OPEN' ? '● ABERTA' : '✓ FECHADA' }}
        </b>
      </header>

      <section class="items" aria-labelledby="invoice-items-title">
        <div class="section-heading">
          <div>
            <small>CONFERÊNCIA</small>
            <h2 id="invoice-items-title">Itens da nota</h2>
          </div>
          <b>{{ item.items.length }} {{ item.items.length === 1 ? 'item' : 'itens' }}</b>
        </div>
        @for (product of item.items; track product.productId) {
          <article>
            <div>
              <strong>{{ product.productCode }}</strong>
              <p>{{ product.description }}</p>
            </div>
            <b>{{ product.quantity }} un.</b>
          </article>
        } @empty {
          <p class="empty">Adicione ao menos um produto antes de fechar a nota.</p>
        }
      </section>

      @if (closing()) {
        <section class="process" role="status" aria-live="polite">
          <span class="spinner" aria-hidden="true"></span>
          <div>
            <strong>Processando fechamento</strong>
            <p>O Billing está confirmando a baixa atômica no Inventory.</p>
          </div>
        </section>
      }

      @if (closeError()) {
        <section class="feedback feedback--error" role="alert">
          <strong>Fechamento não concluído</strong>
          <p>{{ closeError() }}</p>
        </section>
      }

      @if (item.status === 'CLOSED') {
        <section class="feedback feedback--success" role="status">
          <span class="success-mark" aria-hidden="true">✓</span>
          <div>
            <strong>Documento pronto para impressão</strong>
            <p>O estoque foi confirmado e a nota agora é imutável.</p>
          </div>
        </section>
      } @else if (item.processingStatus === 'FAILED' && !closeError() && !closing()) {
        <section class="feedback feedback--warning" role="status">
          <strong>A tentativa anterior não foi concluída</strong>
          <p>A nota continua aberta e pode ser processada novamente com segurança.</p>
        </section>
      }

      <div class="actions">
        @if (item.status === 'OPEN') {
          <button
            data-testid="close-invoice"
            type="button"
            (click)="closeInvoice()"
            [disabled]="
              closing() || item.items.length === 0 || (!!closeError() && !closeRetryable())
            "
            [attr.aria-busy]="closing()"
          >
            {{
              closing()
                ? 'Confirmando estoque…'
                : closeError()
                  ? closeRetryable()
                    ? 'Tentar novamente'
                    : 'Fechamento bloqueado'
                  : 'Fechar e imprimir'
            }}
          </button>
          @if (closeError() && !closeRetryable()) {
            <a class="secondary-link" routerLink="/products">Consultar estoque</a>
          }
          @if (item.processingStatus === 'IDLE') {
            <a class="secondary-link" routerLink="/invoices/new" [queryParams]="{ resume: item.id }"
              >Editar itens</a
            >
          }
        } @else {
          <a
            data-testid="print-invoice"
            class="primary-link"
            [routerLink]="['/print/invoices', item.id]"
            >Visualizar documento</a
          >
        }
        <a class="secondary-link" routerLink="/invoices">Voltar para notas</a>
      </div>
    } @else if (error()) {
      <section class="feedback feedback--error" role="alert">
        <strong>Não foi possível carregar a nota</strong>
        <p>Verifique os serviços e tente novamente pela lista de notas.</p>
      </section>
    } @else {
      <p class="loading" role="status">Carregando nota…</p>
    }
  </section>`,
  styles: [
    `
      .page {
        max-width: 960px;
        padding: 48px 40px;
      }
      .page > a,
      .secondary-link {
        color: var(--korp-navy-800);
        font-weight: 700;
        text-decoration: none;
      }
      header,
      .section-heading,
      article,
      .process,
      .feedback {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 20px;
      }
      header {
        margin: 36px 0 24px;
      }
      header span,
      .section-heading small {
        color: var(--korp-pink-600);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        margin: 4px 0;
        font-size: clamp(2.2rem, 6vw, 3rem);
      }
      h2 {
        margin: 4px 0 0;
      }
      .status {
        color: var(--korp-navy-800);
        font-size: 0.78rem;
      }
      .status--closed {
        color: var(--success-600);
      }
      .items {
        padding: 28px;
        border: 1px solid var(--border);
        background: #fff;
      }
      .section-heading {
        padding-bottom: 16px;
        border-bottom: 1px solid var(--border);
      }
      article {
        padding: 16px 0;
        border-bottom: 1px solid var(--border);
      }
      article:last-child {
        border-bottom: 0;
      }
      article p,
      .process p,
      .feedback p {
        margin: 4px 0 0;
        color: var(--text-700);
      }
      .empty {
        padding: 18px 0 0;
        color: var(--text-700);
      }
      .process,
      .feedback {
        justify-content: flex-start;
        margin-top: 18px;
        padding: 20px 22px;
        border: 1px solid var(--korp-blue-400);
        background: #eef6f8;
      }
      .spinner {
        width: 26px;
        height: 26px;
        flex: 0 0 auto;
        border: 3px solid rgb(43 72 89 / 18%);
        border-top-color: var(--korp-pink-600);
        border-radius: 50%;
        animation: spin 800ms linear infinite;
      }
      .feedback--success {
        border-color: #9dceb9;
        background: #eff9f4;
      }
      .feedback--error {
        border-color: #e1a1ad;
        background: #fff3f5;
      }
      .feedback--warning {
        border-color: #d7bd76;
        background: #fff9e8;
      }
      .success-mark {
        display: grid;
        width: 34px;
        height: 34px;
        flex: 0 0 auto;
        place-items: center;
        border-radius: 50%;
        color: #fff;
        background: var(--success-600);
      }
      .actions {
        display: flex;
        align-items: center;
        gap: 12px;
        margin-top: 24px;
      }
      button,
      .primary-link {
        min-height: 46px;
        padding: 13px 20px;
        border: 0;
        border-radius: 7px;
        color: #fff;
        font: inherit;
        font-weight: 800;
        text-decoration: none;
        background: var(--korp-pink-600);
        cursor: pointer;
      }
      button:disabled {
        cursor: wait;
        opacity: 0.65;
      }
      .secondary-link {
        padding: 13px 8px;
      }
      .loading {
        margin-top: 40px;
        color: var(--text-700);
      }
      @keyframes spin {
        to {
          transform: rotate(360deg);
        }
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        header {
          align-items: flex-start;
          flex-direction: column;
        }
        .actions {
          align-items: stretch;
          flex-direction: column;
        }
        button,
        .primary-link,
        .secondary-link {
          width: 100%;
          text-align: center;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InvoiceDetailPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(InvoiceApi);
  protected readonly invoice = signal<Invoice | null>(null);
  protected readonly error = signal(false);
  protected readonly closing = signal(false);
  protected readonly closeError = signal<string | null>(null);
  protected readonly closeRetryable = signal(true);

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id') ?? '';
    this.api.get(id).subscribe({
      next: (invoice) => this.invoice.set(invoice),
      error: () => this.error.set(true),
    });
  }

  protected closeInvoice(): void {
    const invoice = this.invoice();
    if (!invoice || invoice.status !== 'OPEN' || invoice.items.length === 0 || this.closing())
      return;

    this.closing.set(true);
    this.closeError.set(null);
    this.closeRetryable.set(true);
    this.api
      .close(invoice.id)
      .pipe(finalize(() => this.closing.set(false)))
      .subscribe({
        next: (closed) => this.invoice.set(closed),
        error: (error: HttpErrorResponse) => {
          this.invoice.update((current) =>
            current ? { ...current, processingStatus: 'FAILED' } : current,
          );
          const retryable = error.error?.retryable;
          this.closeRetryable.set(retryable === true || (retryable == null && error.status >= 500));
          this.closeError.set(this.closeErrorMessage(error));
        },
      });
  }

  private closeErrorMessage(error: HttpErrorResponse): string {
    const type = error.error?.type;
    if (type === 'INSUFFICIENT_STOCK') {
      return 'O estoque disponível não atende todos os itens. Nenhuma baixa foi realizada e esta nota permanece bloqueada para preservar a operação.';
    }
    if (error.status === 503 || type === 'INVENTORY_UNAVAILABLE') {
      return 'O Inventory está temporariamente indisponível. A nota continua aberta; tente novamente quando o serviço retornar.';
    }
    return 'A nota continua aberta e nenhuma nova impressão foi liberada. Tente novamente.';
  }
}
