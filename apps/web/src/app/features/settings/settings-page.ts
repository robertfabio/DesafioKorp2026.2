import { ChangeDetectionStrategy, Component } from '@angular/core';
import { RouterLink } from '@angular/router';
@Component({
  selector: 'app-settings-page',
  imports: [RouterLink],
  template: `<section class="page">
    <span>CONFIGURAÇÕES</span>
    <h1>Ambiente</h1>
    <p>Parâmetros visíveis do produto demonstrativo.</p>
    <div>
      <article>
        <small>DOCUMENTO</small><strong>Emissão simplificada</strong>
        <p>Saída marcada como sem valor fiscal.</p>
      </article>
      <article>
        <small>INTEGRAÇÃO</small><strong>Microsserviços</strong>
        <p>Billing e Inventory com bancos independentes.</p>
      </article>
      <article>
        <small>INTERFACE</small><strong>Korp Design System</strong>
        <p>Montserrat, Navy, Blue e Pink.</p>
      </article>
    </div>
    <nav>
      <a routerLink="/admin/ai-explainer">Explicador por IA</a
      ><a routerLink="/admin/health">Saúde do sistema</a>
    </nav>
  </section>`,
  styles: [
    `
      .page {
        max-width: 1000px;
        padding: 48px 40px;
      }
      .page > span,
      small {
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
      article p {
        color: var(--text-700);
      }
      .page > div {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 16px;
        margin-top: 30px;
      }
      article {
        padding: 24px;
        border: 1px solid var(--border);
        background: #fff;
      }
      article strong {
        display: block;
        margin-top: 12px;
      }
      nav {
        display: flex;
        gap: 12px;
        margin-top: 24px;
      }
      nav a {
        color: var(--korp-navy-800);
        font-weight: 700;
      }
      @media (max-width: 760px) {
        .page {
          padding: 30px 18px;
        }
        .page > div {
          grid-template-columns: 1fr;
        }
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SettingsPage {}
