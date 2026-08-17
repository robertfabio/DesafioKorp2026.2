import { ChangeDetectionStrategy, Component } from '@angular/core';
@Component({
  selector: 'app-operations-page',
  template: `<section class="page">
    <span>PROCESSAMENTO</span>
    <h1>Operações</h1>
    <p>Acompanhe fechamentos, falhas e recuperações.</p>
    <div>
      <b>Nenhuma operação iniciada</b>
      <p>As operações aparecerão após o fechamento assíncrono de uma nota.</p>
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
      .page > p {
        color: var(--text-700);
      }
      div {
        margin-top: 32px;
        padding: 60px;
        text-align: center;
        border: 1px solid var(--border);
        background: #fff;
      }
      div p {
        color: var(--text-700);
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        div {
          padding: 40px 20px;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OperationsPage {}
