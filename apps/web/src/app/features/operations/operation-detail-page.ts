import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
@Component({
  selector: 'app-operation-detail-page',
  imports: [RouterLink],
  template: `<section class="page">
    <a routerLink="/operations">← Operações</a><span>OPERAÇÃO {{ id }}</span>
    <h1>Fechamento da nota</h1>
    <ol>
      <li class="done">
        <b>1</b>
        <div>
          <strong>Solicitação preparada</strong>
          <p>A nota está pronta para iniciar o fechamento.</p>
        </div>
      </li>
      <li class="current">
        <b>2</b>
        <div>
          <strong>Integração assíncrona pendente</strong>
          <p>RabbitMQ, Saga e SSE serão conectados na próxima etapa.</p>
        </div>
      </li>
      <li>
        <b>3</b>
        <div><strong>Baixa de estoque</strong></div>
      </li>
      <li>
        <b>4</b>
        <div><strong>Documento pronto</strong></div>
      </li>
    </ol>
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
        color: var(--korp-pink-500);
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
        border-color: var(--korp-pink-500);
        background: #fff;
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
