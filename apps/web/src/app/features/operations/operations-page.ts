import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { InvoiceApi } from '../invoices/data-access/invoice-api';
import { Invoice } from '../invoices/domain/invoice';

@Component({
  selector: 'app-operations-page',
  imports: [RouterLink],
  template: `<section class="page">
    <span>PROCESSAMENTO</span>
    <h1>Operações de fechamento</h1>
    <p>Acompanhe conclusões e retentativas registradas pelo Billing.</p>

    @if (loading()) {
      <div class="state" role="status">Carregando operações…</div>
    } @else if (error()) {
      <div class="state state--error" role="alert">
        <strong>Não foi possível consultar o sistema</strong>
        <button type="button" (click)="load()">Tentar novamente</button>
      </div>
    } @else if (operations().length === 0) {
      <div class="state">
        <strong>Nenhum fechamento iniciado</strong>
        <p>As operações aparecerão quando uma nota entrar em processamento.</p>
        <a routerLink="/invoices">Abrir notas fiscais</a>
      </div>
    } @else {
      <div class="list">
        @for (invoice of operations(); track invoice.id) {
          <a [routerLink]="['/invoices', invoice.id]">
            <div>
              <small>NOTA</small><strong>#{{ invoice.number }}</strong>
            </div>
            <span
              class="status"
              [class]="'status status--' + invoice.processingStatus.toLowerCase()"
            >
              {{ statusLabel(invoice) }}
            </span>
            <p>{{ statusDescription(invoice) }}</p>
            <i aria-hidden="true">→</i>
          </a>
        }
      </div>
    }
  </section>`,
  styles: [
    `
      .page {
        max-width: 1000px;
        padding: 48px 40px;
      }
      .page > span,
      small {
        color: var(--korp-pink-600);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        margin: 5px 0;
        font-size: clamp(2rem, 5vw, 3rem);
      }
      .page > p,
      .list p,
      .state p {
        color: var(--text-700);
      }
      .state,
      .list {
        margin-top: 32px;
        border: 1px solid var(--border);
        background: #fff;
      }
      .state {
        display: grid;
        justify-items: center;
        gap: 14px;
        padding: 54px 24px;
        text-align: center;
      }
      .state--error {
        border-color: #e1a1ad;
        background: #fff3f5;
      }
      button,
      .state a {
        padding: 11px 17px;
        border: 0;
        border-radius: 6px;
        color: #fff;
        font: inherit;
        font-weight: 800;
        text-decoration: none;
        background: var(--korp-navy-800);
        cursor: pointer;
      }
      .list a {
        display: grid;
        grid-template-columns: 100px 150px 1fr 24px;
        align-items: center;
        gap: 18px;
        min-height: 88px;
        padding: 16px 24px;
        border-bottom: 1px solid var(--border);
        color: var(--text-950);
        text-decoration: none;
      }
      .list a:hover {
        background: var(--surface-50);
      }
      .list a > div {
        display: grid;
      }
      .list p {
        margin: 0;
        font-size: 0.82rem;
      }
      .list i {
        color: var(--korp-pink-600);
        font-style: normal;
      }
      .status {
        font-size: 0.7rem;
        font-weight: 800;
      }
      .status--completed {
        color: var(--success-600);
      }
      .status--failed {
        color: var(--danger-600);
      }
      .status--processing {
        color: var(--korp-navy-800);
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        .list a {
          grid-template-columns: 1fr auto 20px;
        }
        .list p {
          display: none;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OperationsPage implements OnInit {
  private readonly api = inject(InvoiceApi);
  protected readonly operations = signal<readonly Invoice[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal(false);

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.error.set(false);
    this.api.listAll().subscribe({
      next: (invoices) => {
        this.operations.set(invoices.filter((invoice) => invoice.processingStatus !== 'IDLE'));
        this.loading.set(false);
      },
      error: () => {
        this.error.set(true);
        this.loading.set(false);
      },
    });
  }

  protected statusLabel(invoice: Invoice): string {
    if (invoice.processingStatus === 'COMPLETED') return '✓ CONCLUÍDA';
    if (invoice.processingStatus === 'FAILED') return '! NOVA TENTATIVA';
    return '● PROCESSANDO';
  }

  protected statusDescription(invoice: Invoice): string {
    if (invoice.processingStatus === 'COMPLETED') return 'Estoque confirmado e documento liberado.';
    if (invoice.processingStatus === 'FAILED')
      return 'A nota continua aberta e pode ser retomada com segurança.';
    return 'O Billing está confirmando a baixa no Inventory.';
  }
}
