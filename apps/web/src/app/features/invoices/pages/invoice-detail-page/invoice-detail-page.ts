import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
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
          <span>NOTA FISCAL</span>
          <h1>#{{ item.number }}</h1>
        </div>
        <b>{{ item.status === 'OPEN' ? '● ABERTA' : '✓ FECHADA' }}</b>
      </header>
      <section>
        <h2>Itens</h2>
        @for (product of item.items; track product.productId) {
          <article>
            <div>
              <strong>{{ product.productCode }}</strong>
              <p>{{ product.description }}</p>
            </div>
            <b>{{ product.quantity }} un.</b>
          </article>
        } @empty {
          <p>Nenhum produto adicionado.</p>
        }
      </section>
      <div class="actions">
        <a [routerLink]="['/operations', item.id]">Fechar e imprimir</a
        ><a [routerLink]="['/print/invoices', item.id]">Visualizar documento</a>
      </div>
    } @else if (error()) {
      <p role="alert">Nota não encontrada.</p>
    } @else {
      <p>Carregando…</p>
    }
  </section>`,
  styles: [
    `
      .page {
        max-width: 960px;
        padding: 48px 40px;
      }
      .page > a {
        color: var(--korp-navy-800);
        font-weight: 700;
        text-decoration: none;
      }
      header {
        display: flex;
        justify-content: space-between;
        align-items: end;
        margin: 36px 0 24px;
      }
      header span {
        color: var(--korp-pink-500);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        margin: 4px 0;
        font-size: 3rem;
      }
      header b {
        color: var(--korp-navy-800);
      }
      section section {
        padding: 28px;
        border: 1px solid var(--border);
        background: #fff;
      }
      article {
        display: flex;
        justify-content: space-between;
        padding: 16px 0;
        border-bottom: 1px solid var(--border);
      }
      article p {
        margin: 4px 0;
        color: var(--text-700);
      }
      .actions {
        display: flex;
        gap: 12px;
        margin-top: 24px;
      }
      .actions a {
        padding: 13px 18px;
        border-radius: 7px;
        color: #fff;
        font-weight: 700;
        text-decoration: none;
        background: var(--korp-pink-500);
      }
      .actions a:last-child {
        background: var(--korp-navy-800);
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        .actions {
          flex-direction: column;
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
  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id');
    this.api.list().subscribe({
      next: (list) => {
        const item = list.find((i) => i.id === id);
        if (item) this.invoice.set(item);
        else this.error.set(true);
      },
      error: () => this.error.set(true),
    });
  }
}
