import { ChangeDetectionStrategy, Component } from '@angular/core';
import { RouterLink } from '@angular/router';
@Component({
  selector: 'app-not-found-page',
  imports: [RouterLink],
  template: `<section>
    <b>404</b><span>ROTA NÃO ENCONTRADA</span>
    <h1>Esta área não existe.</h1>
    <p>Volte ao dashboard para continuar a operação.</p>
    <a routerLink="/dashboard">Ir para o dashboard</a>
  </section>`,
  styles: [
    `
      section {
        display: grid;
        min-height: calc(100vh - 76px);
        padding: 40px;
        place-content: center;
        text-align: center;
      }
      b {
        color: var(--korp-blue-400);
        font-size: 7rem;
        line-height: 1;
      }
      span {
        color: var(--korp-pink-600);
        font-size: 0.68rem;
        font-weight: 800;
        letter-spacing: 0.14em;
      }
      h1 {
        margin: 12px 0 5px;
      }
      p {
        color: var(--text-700);
      }
      a {
        margin-top: 18px;
        padding: 13px 18px;
        border-radius: 7px;
        color: #fff;
        font-weight: 700;
        text-decoration: none;
        background: var(--korp-navy-800);
      }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NotFoundPage {}
