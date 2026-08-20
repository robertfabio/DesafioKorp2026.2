import { ChangeDetectionStrategy, Component } from '@angular/core';
@Component({
  selector: 'app-ai-explainer-page',
  template: `<section class="page">
    <span>ASSISTÊNCIA OPERACIONAL</span>
    <h1>Explicador de operação</h1>
    <p>
      A IA traduzirá timelines técnicas em explicações claras, sem decidir estoque, tributos ou
      autorização fiscal.
    </p>
    <article>
      <label
        >Operação<select disabled>
          <option>Selecione uma operação concluída</option>
        </select></label
      ><button disabled>Explicar operação</button>
      <div>
        <b>Nenhuma análise disponível</b>
        <p>
          A funcionalidade será habilitada depois que as operações possuírem timeline sanitizada.
        </p>
      </div>
    </article>
  </section>`,
  styles: [
    `
      .page {
        max-width: 900px;
        padding: 48px 40px;
      }
      .page > span {
        color: var(--korp-pink-600);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        font-size: 3rem;
        margin: 5px 0;
      }
      .page > p,
      article p {
        color: var(--text-700);
      }
      article {
        display: grid;
        gap: 18px;
        margin-top: 30px;
        padding: 30px;
        border: 1px solid var(--border);
        background: #fff;
      }
      label {
        display: grid;
        gap: 8px;
        font-weight: 700;
      }
      select,
      button {
        min-height: 44px;
        padding: 0 12px;
      }
      button {
        border: 0;
        color: #fff;
        font-weight: 700;
        background: var(--korp-pink-600);
      }
      button:disabled,
      select:disabled {
        opacity: 0.55;
      }
      article div {
        padding: 32px;
        text-align: center;
        background: var(--surface-50);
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
export class AiExplainerPage {}
