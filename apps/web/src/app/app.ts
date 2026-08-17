import {
  ChangeDetectionStrategy,
  Component,
  HostListener,
  computed,
  inject,
  signal,
} from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter, map } from 'rxjs';

interface Command {
  readonly label: string;
  readonly description: string;
  readonly path: string;
  readonly keywords: string;
}
interface PageContext {
  readonly section: string;
  readonly title: string;
}

@Component({
  selector: 'app-root',
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class App {
  private readonly router = inject(Router);
  private readonly currentPath = toSignal(
    this.router.events.pipe(
      filter((event): event is NavigationEnd => event instanceof NavigationEnd),
      map((event) => event.urlAfterRedirects),
    ),
    { initialValue: this.router.url },
  );

  protected readonly commandOpen = signal(false);
  protected readonly notificationsOpen = signal(false);
  protected readonly query = signal('');
  private readonly commands: readonly Command[] = [
    {
      label: 'Visão geral',
      description: 'Abrir os indicadores da operação fiscal',
      path: '/dashboard',
      keywords: 'dashboard inicio indicadores',
    },
    {
      label: 'Produtos',
      description: 'Consultar e cadastrar produtos',
      path: '/products',
      keywords: 'produto estoque cadastro',
    },
    {
      label: 'Nova nota fiscal',
      description: 'Iniciar uma emissão fiscal',
      path: '/invoices/new',
      keywords: 'nota fiscal emitir criar nfe',
    },
    {
      label: 'Notas fiscais',
      description: 'Consultar documentos emitidos',
      path: '/invoices',
      keywords: 'notas documentos fiscais consulta',
    },
    {
      label: 'Operações',
      description: 'Acompanhar o processamento distribuído',
      path: '/operations',
      keywords: 'operacao saga processamento rastreabilidade',
    },
    {
      label: 'Administração',
      description: 'Saúde, auditoria e configurações',
      path: '/admin',
      keywords: 'admin saude auditoria configuracoes',
    },
  ];

  protected readonly filteredCommands = computed(() => {
    const query = this.normalize(this.query());
    return query
      ? this.commands.filter((command) =>
          this.normalize(`${command.label} ${command.description} ${command.keywords}`).includes(
            query,
          ),
        )
      : this.commands;
  });

  protected readonly context = computed<PageContext>(() => {
    const path = this.currentPath().split('?')[0];
    if (path === '/dashboard' || path === '/')
      return { section: 'Operação fiscal', title: 'Visão geral' };
    if (path === '/products') return { section: 'Cadastros', title: 'Produtos' };
    if (path.startsWith('/products/'))
      return { section: 'Cadastros / Produtos', title: 'Detalhes do produto' };
    if (path === '/invoices/new') return { section: 'Notas fiscais', title: 'Nova emissão' };
    if (path === '/invoices') return { section: 'Operação fiscal', title: 'Notas fiscais' };
    if (path.startsWith('/invoices/'))
      return { section: 'Notas fiscais', title: 'Detalhes da nota' };
    if (path === '/operations') return { section: 'Engenharia', title: 'Operações' };
    if (path.startsWith('/operations/'))
      return { section: 'Engenharia / Operações', title: 'Rastreabilidade' };
    if (path === '/admin') return { section: 'Sistema', title: 'Administração' };
    if (path === '/admin/health') return { section: 'Administração', title: 'Saúde dos serviços' };
    if (path === '/admin/audit') return { section: 'Administração', title: 'Auditoria' };
    if (path === '/admin/ai-explainer')
      return { section: 'Administração', title: 'Explicações com IA' };
    if (path === '/admin/settings') return { section: 'Administração', title: 'Configurações' };
    return { section: 'NFZIN', title: 'Página não encontrada' };
  });

  @HostListener('document:keydown', ['$event'])
  protected handleKeyboard(event: KeyboardEvent): void {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
      event.preventDefault();
      this.toggleCommands();
    } else if (event.key === 'Escape') this.closeOverlays();
  }
  protected toggleCommands(): void {
    this.commandOpen.update((open) => !open);
    this.notificationsOpen.set(false);
    if (!this.commandOpen()) this.query.set('');
  }
  protected toggleNotifications(): void {
    this.notificationsOpen.update((open) => !open);
    this.commandOpen.set(false);
  }
  protected closeOverlays(): void {
    this.commandOpen.set(false);
    this.notificationsOpen.set(false);
    this.query.set('');
  }
  protected updateQuery(event: Event): void {
    this.query.set((event.target as HTMLInputElement).value);
  }
  protected navigate(command: Command): void {
    void this.router.navigateByUrl(command.path);
    this.closeOverlays();
  }
  private normalize(value: string): string {
    return value
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .trim();
  }
}
