import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
@Component({
  selector: 'app-operation-detail-page',
  imports: [RouterLink],
  template: `<section class="page">
    <a routerLink="/operations">← Operações</a><span>OPERAÇÃO {{ id }}</span>
    <h1>Fluxo de fechamento</h1>
    <ol>
      <li class="done">
        <b>1</b>
        <div>
          <strong>Itens bloqueados</strong>
          <p>O Billing preserva o conteúdo da nota antes de iniciar a baixa.</p>
        </div>
      </li>
      <li class="current">
        <b>2</b>
        <div>
          <strong>Consumo idempotente</strong>
          <p>O Billing solicita ao Inventory uma baixa atômica por HTTP.</p>
        </div>
      </li>
      <li>
        <b>3</b>
        <div>
          <strong>Recuperação segura</strong>
          <p>Uma falha mantém a nota aberta e permite repetir a mesma operação.</p>
        </div>
      </li>
      <li>
        <b>4</b>
        <div>
          <strong>Documento liberado</strong>
          <p>A impressão só aparece depois da confirmação do estoque.</p>
        </div>
      </li>
    </ol>
    <a class="invoice-link" [routerLink]="['/invoices', id]">Abrir a nota relacionada</a>
  </section>`,
  styles: [
    `
      .page {
        max-width: 850px;
        padding: 48px 40px;
      }
      .page > a {
        color: var(--korp-navy-800);
        font-weight: 700;
        text-decoration: none;
      }
      .page > span {
        display: block;
        margin-top: 36px;
        color: var(--korp-pink-600);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.12em;
      }
      h1 {
        font-size: 2.6rem;
      }
      ol {
        margin-top: 32px;
        padding: 0;
        list-style: none;
      }
      li {
        display: flex;
        gap: 18px;
        min-height: 90px;
        padding: 18px;
        border-left: 3px solid var(--border);
      }
      li > b {
        display: grid;
        width: 34px;
        height: 34px;
        place-items: center;
        background: var(--surface-50);
      }
      li p {
        color: var(--text-700);
      }
      li.done {
        border-color: var(--success-600);
      }
      li.current {
        border-color: var(--korp-pink-600);
        background: #fff;
      }
      .invoice-link {
        display: inline-block;
        margin-top: 20px;
        color: var(--korp-navy-800);
        font-weight: 800;
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OperationDetailPage {
  protected readonly id = inject(ActivatedRoute).snapshot.paramMap.get('id') ?? '';
}
