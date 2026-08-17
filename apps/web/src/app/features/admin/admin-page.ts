import { ChangeDetectionStrategy, Component } from '@angular/core';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-admin-page',
  imports: [RouterLink],
  template: `
    <section class="page">
      <header>
        <span>ENGENHARIA E DEMONSTRAÇÃO</span>
        <h1>Administração</h1>
        <p>Diagnóstico, rastreabilidade e recursos usados para validar o desafio.</p>
      </header>
      <div class="grid">
        <a routerLink="/admin/health"
          ><b>01</b>
          <div>
            <strong>Saúde do sistema</strong>
            <p>Billing, Inventory e dependências.</p>
          </div>
          <i>→</i></a
        >
        <a routerLink="/admin/audit"
          ><b>02</b>
          <div>
            <strong>Auditoria</strong>
            <p>Eventos e correlação operacional.</p>
          </div>
          <i>→</i></a
        >
        <a routerLink="/admin/ai-explainer"
          ><b>03</b>
          <div>
            <strong>Explicador IA</strong>
            <p>Leitura sanitizada de operações.</p>
          </div>
          <i>→</i></a
        >
        <a routerLink="/admin/settings"
          ><b>04</b>
          <div>
            <strong>Configurações técnicas</strong>
            <p>Ambiente e contratos ativos.</p>
          </div>
          <i>→</i></a
        >
      </div>
    </section>
  `,
  styles: [
    `
      .page {
        max-width: 1050px;
        padding: 48px 40px;
      }
      header span {
        color: var(--korp-pink-500);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        margin: 5px 0 8px;
        font-size: clamp(2rem, 4vw, 3rem);
      }
      header p,
      .grid p {
        color: var(--text-700);
      }
      .grid {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 16px;
        margin-top: 32px;
      }
      .grid a {
        display: grid;
        grid-template-columns: 42px 1fr auto;
        align-items: center;
        gap: 16px;
        min-height: 120px;
        padding: 24px;
        border: 1px solid var(--border);
        color: var(--text-950);
        text-decoration: none;
        background: #fff;
        transition:
          transform var(--motion-fast) var(--ease-out),
          border-color var(--motion-fast),
          box-shadow var(--motion-fast);
      }
      .grid a:hover {
        transform: translateY(-3px);
        border-color: var(--korp-blue-400);
        box-shadow: 0 14px 30px rgb(23 45 56 / 10%);
      }
      .grid a:active {
        transform: translateY(0) scale(0.99);
      }
      .grid b {
        display: grid;
        width: 40px;
        height: 40px;
        place-items: center;
        color: #fff;
        background: var(--korp-navy-800);
      }
      .grid strong {
        font-size: 1rem;
      }
      .grid p {
        margin: 5px 0 0;
        font-size: 0.82rem;
      }
      .grid i {
        color: var(--korp-pink-500);
        font-size: 1.5rem;
        font-style: normal;
        transition: transform var(--motion-fast) var(--ease-out);
      }
      .grid a:hover i {
        transform: translateX(4px);
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        .grid {
          grid-template-columns: 1fr;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AdminPage {}
