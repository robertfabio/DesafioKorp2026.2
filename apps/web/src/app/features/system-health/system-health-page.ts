import { HttpClient } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { catchError, forkJoin, map, of } from 'rxjs';
type Health = { name: string; healthy: boolean };
@Component({
  selector: 'app-system-health-page',
  template: `<section class="page">
    <span>INFRAESTRUTURA</span>
    <h1>Saúde do sistema</h1>
    <p>Disponibilidade observada pelo ponto de entrada da aplicação.</p>
    <div>
      @for (service of services(); track service.name) {
        <article>
          <i [class.ok]="service.healthy"></i><strong>{{ service.name }}</strong
          ><b>{{ service.healthy ? 'SAUDÁVEL' : 'INDISPONÍVEL' }}</b>
        </article>
      }
    </div>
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
      .page > p {
        color: var(--text-700);
      }
      div {
        margin-top: 30px;
        border: 1px solid var(--border);
        background: #fff;
      }
      article {
        display: grid;
        grid-template-columns: 18px 1fr auto;
        align-items: center;
        gap: 14px;
        padding: 20px 24px;
        border-bottom: 1px solid var(--border);
      }
      i {
        width: 10px;
        height: 10px;
        border-radius: 50%;
        background: var(--danger-600);
      }
      i.ok {
        background: var(--success-600);
      }
      article b {
        font-size: 0.68rem;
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
export class SystemHealthPage implements OnInit {
  private readonly http = inject(HttpClient);
  protected readonly services = signal<Health[]>([]);
  ngOnInit(): void {
    const check = (name: string, url: string) =>
      this.http.get(url, { observe: 'response', responseType: 'text' }).pipe(
        map(() => ({ name, healthy: true })),
        catchError(() => of({ name, healthy: false })),
      );
    forkJoin([
      check('Inventory API', '/health/inventory'),
      check('Billing API', '/health/billing'),
    ]).subscribe((value) => this.services.set(value));
  }
}
