import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { InvoiceApi } from '../invoices/data-access/invoice-api';
import { Invoice } from '../invoices/domain/invoice';

@Component({
  selector: 'app-invoice-print-page',
  imports: [RouterLink],
  template: `@if (invoice(); as item) {
      @if (item.status === 'CLOSED') {
        <div class="toolbar">
          <a [routerLink]="['/invoices', item.id]">← Voltar para a nota</a>
          <button data-testid="print-document" type="button" (click)="print()">
            Imprimir documento
          </button>
        </div>
        <main class="document">
          <header>
            <div><b>NFZIN</b><span>DOCUMENTO PARA IMPRESSÃO</span></div>
            <strong>SEM VALOR FISCAL</strong>
          </header>
          <section class="meta">
            <div>
              <small>NÚMERO</small><b>#{{ item.number }}</b>
            </div>
            <div><small>STATUS</small><b>FECHADA</b></div>
          </section>
          <h1>Itens da nota</h1>
          <div class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Código</th>
                  <th>Descrição</th>
                  <th>Quantidade</th>
                </tr>
              </thead>
              <tbody>
                @for (product of item.items; track product.productId) {
                  <tr>
                    <td>{{ product.productCode }}</td>
                    <td>{{ product.description }}</td>
                    <td>{{ product.quantity }}</td>
                  </tr>
                }
              </tbody>
            </table>
          </div>
          <footer>
            Documento demonstrativo do desafio técnico. Não representa NF-e ou NFS-e autorizada.
          </footer>
        </main>
      } @else {
        <section class="blocked" role="alert">
          <span aria-hidden="true">!</span>
          <h1>Finalize a nota antes de imprimir</h1>
          <p>
            A impressão só é liberada depois que o Inventory confirma a baixa de todos os itens.
          </p>
          <a [routerLink]="['/invoices', item.id]">Voltar e fechar a nota</a>
        </section>
      }
    } @else if (error()) {
      <section class="blocked" role="alert">
        <span aria-hidden="true">!</span>
        <h1>Documento indisponível</h1>
        <p>Não foi possível carregar esta nota.</p>
        <a routerLink="/invoices">Voltar para notas</a>
      </section>
    } @else {
      <p class="loading" role="status">Carregando documento…</p>
    }`,
  styles: [
    `
      .toolbar {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 16px;
        padding: 16px 24px;
        background: var(--korp-navy-900);
      }
      .toolbar a {
        color: #fff;
        font-weight: 700;
        text-decoration: none;
      }
      button,
      .blocked a {
        padding: 11px 18px;
        border: 0;
        border-radius: 6px;
        color: #fff;
        font: inherit;
        font-weight: 800;
        text-decoration: none;
        background: var(--korp-pink-600);
        cursor: pointer;
      }
      .document {
        max-width: 900px;
        margin: 32px auto;
        padding: 44px;
        border: 1px solid #aaa;
        background: #fff;
      }
      header {
        display: flex;
        justify-content: space-between;
        gap: 24px;
        padding-bottom: 24px;
        border-bottom: 3px solid var(--korp-navy-800);
      }
      header div {
        display: grid;
      }
      header div b {
        font-size: 1.8rem;
      }
      header span,
      small {
        font-size: 0.68rem;
        letter-spacing: 0.1em;
      }
      .meta {
        display: flex;
        gap: 70px;
        padding: 24px 0;
      }
      .meta div {
        display: grid;
        gap: 5px;
      }
      h1 {
        font-size: 1.2rem;
      }
      .table-wrap {
        overflow-x: auto;
      }
      table {
        width: 100%;
        border-collapse: collapse;
      }
      th,
      td {
        padding: 12px;
        border: 1px solid #bbb;
        text-align: left;
      }
      th:last-child,
      td:last-child {
        text-align: right;
      }
      footer {
        margin-top: 50px;
        padding-top: 16px;
        border-top: 1px solid #bbb;
        font-size: 0.72rem;
      }
      .blocked {
        max-width: 620px;
        margin: 64px auto;
        padding: 48px 36px;
        border: 1px solid var(--border);
        text-align: center;
        background: #fff;
      }
      .blocked span {
        display: grid;
        width: 48px;
        height: 48px;
        margin: 0 auto 18px;
        place-items: center;
        border-radius: 50%;
        color: #fff;
        font-weight: 900;
        background: var(--danger-600);
      }
      .blocked h1 {
        font-size: 1.7rem;
      }
      .blocked p {
        margin: 0 0 28px;
        color: var(--text-700);
        line-height: 1.6;
      }
      .loading {
        padding: 60px 20px;
        color: var(--text-700);
        text-align: center;
      }
      @media (max-width: 760px) {
        .toolbar {
          align-items: stretch;
          flex-direction: column;
        }
        .document {
          margin: 16px;
          padding: 24px 18px;
        }
        header {
          align-items: flex-start;
          flex-direction: column;
        }
      }
      @media print {
        .toolbar {
          display: none;
        }
        .document {
          max-width: none;
          margin: 0;
          padding: 0;
          border: 0;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InvoicePrintPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(InvoiceApi);
  protected readonly invoice = signal<Invoice | null>(null);
  protected readonly error = signal(false);

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id') ?? '';
    this.api.get(id).subscribe({
      next: (invoice) => this.invoice.set(invoice),
      error: () => this.error.set(true),
    });
  }

  protected print(): void {
    window.print();
  }
}
