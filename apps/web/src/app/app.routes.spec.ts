import { routes } from './app.routes';

describe('application routes', () => {
  it('exposes every product and operation page', () => {
    const paths = routes.map((route) => route.path);

    expect(paths).toEqual(
      expect.arrayContaining([
        'dashboard',
        'products',
        'products/:id',
        'invoices',
        'invoices/new',
        'invoices/:id',
        'operations',
        'operations/:id',
        'print/invoices/:id',
        'admin',
        'admin/health',
        'admin/settings',
        '**',
      ]),
    );
    expect(paths).not.toContain('admin/ai-explainer');
  });
});
