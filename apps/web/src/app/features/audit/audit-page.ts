import { ChangeDetectionStrategy, Component } from '@angular/core';
@Component({
  selector: 'app-audit-page',
  template: `<section class="page">
    <span>RASTREABILIDADE</span>
    <h1>Auditoria</h1>
    <p>Eventos de negócio organizados por correlação.</p>
    <div>
      <h2>Audit trail preparado</h2>
      <p>
        Criação, inclusão de item, fechamento e consumo de estoque aparecerão aqui quando o catálogo
        de eventos estiver conectado.
      </p>
      <code>event_id · correlation_id · aggregate_id · occurred_at</code>
    </div>
  </section>`,
  styles: [
    `
      .page {
        max-width: 1000px;
        padding: 48px 40px;
      }
      .page > span {
        color: var(--korp-pink-500);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        font-size: 3rem;
        margin: 5px 0;
      }
      .page > p,
      div p {
        color: var(--text-700);
      }
      div {
        margin-top: 30px;
        padding: 36px;
        border: 1px solid var(--border);
        background: #fff;
      }
      code {
        display: block;
        margin-top: 24px;
        padding: 14px;
        color: var(--korp-blue-400);
        background: var(--korp-navy-900);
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
export class AuditPage {}
