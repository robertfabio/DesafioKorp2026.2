import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { AdminPage } from './admin-page';

describe('AdminPage', () => {
  it('only presents capabilities available in the executable MVP', async () => {
    await TestBed.configureTestingModule({
      imports: [AdminPage],
      providers: [provideRouter([])],
    }).compileComponents();
    const fixture = TestBed.createComponent(AdminPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Saúde do sistema');
    expect(fixture.nativeElement.textContent).toContain('Configurações técnicas');
    expect(fixture.nativeElement.textContent).not.toContain('Auditoria');
    expect(fixture.nativeElement.textContent).not.toContain('Explicador IA');
  });
});
