import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { InvoiceApi } from '../invoices/data-access/invoice-api';
import { Invoice } from '../invoices/domain/invoice';
@Component({
  selector: 'app-invoice-print-page',
  template: `<div class="toolbar"><button (click)="print()">Imprimir</button></div>
    @if (invoice(); as item) {
      <main>
        <header>
          <div><b>NFZIN</b><span>DOCUMENTO AUXILIAR</span></div>
          <strong>SEM VALOR FISCAL</strong>
        </header>
        <section class="meta">
          <div>
            <small>NÚMERO</small><b>#{{ item.number }}</b>
          </div>
          <div>
            <small>STATUS</small><b>{{ item.status === 'OPEN' ? 'ABERTA' : 'FECHADA' }}</b>
          </div>
        </section>
        <h1>Itens da nota</h1>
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
        <footer>Documento demonstrativo do desafio técnico. Não representa NF-e autorizada.</footer>
      </main>
    } @else {
      <p class="loading">Carregando documento…</p>
    }`,
  styles: [
    `
      .toolbar {
        padding: 16px;
        text-align: right;
        background: var(--korp-navy-900);
      }
      button {
        padding: 10px 18px;
        border: 0;
        color: #fff;
        font-weight: 700;
        background: var(--korp-pink-500);
      }
      main {
        max-width: 900px;
        margin: 32px auto;
        padding: 44px;
        border: 1px solid #aaa;
        background: #fff;
      }
      header {
        display: flex;
        justify-content: space-between;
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
      footer {
        margin-top: 50px;
        padding-top: 16px;
        border-top: 1px solid #bbb;
        font-size: 0.72rem;
      }
      .loading {
        text-align: center;
      }
      @media print {
        .toolbar {
          display: none;
        }
        main {
          margin: 0;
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
  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id');
    this.api.list().subscribe((list) => this.invoice.set(list.find((i) => i.id === id) ?? null));
  }
  protected print(): void {
    window.print();
  }
}
