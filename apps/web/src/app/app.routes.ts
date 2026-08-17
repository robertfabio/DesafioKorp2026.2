import { Routes } from '@angular/router';

export const routes: Routes = [
  {
    path: 'dashboard',
    loadComponent: () => import('./features/dashboard/dashboard-page').then((m) => m.DashboardPage),
  },
  {
    path: 'products',
    loadComponent: () =>
      import('./features/products/pages/products-page/products-page').then(
        (module) => module.ProductsPage,
      ),
  },
  {
    path: 'products/:id',
    loadComponent: () =>
      import('./features/products/pages/product-detail-page/product-detail-page').then(
        (m) => m.ProductDetailPage,
      ),
  },
  {
    path: 'invoices',
    loadComponent: () =>
      import('./features/invoices/pages/invoices-page/invoices-page').then(
        (module) => module.InvoicesPage,
      ),
  },
  {
    path: 'invoices/new',
    loadComponent: () =>
      import('./features/invoices/pages/invoice-create-page/invoice-create-page').then(
        (m) => m.InvoiceCreatePage,
      ),
  },
  {
    path: 'invoices/:id',
    loadComponent: () =>
      import('./features/invoices/pages/invoice-detail-page/invoice-detail-page').then(
        (m) => m.InvoiceDetailPage,
      ),
  },
  {
    path: 'operations',
    loadComponent: () =>
      import('./features/operations/operations-page').then((m) => m.OperationsPage),
  },
  {
    path: 'operations/:id',
    loadComponent: () =>
      import('./features/operations/operation-detail-page').then((m) => m.OperationDetailPage),
  },
  {
    path: 'print/invoices/:id',
    loadComponent: () =>
      import('./features/print/invoice-print-page').then((m) => m.InvoicePrintPage),
  },
  {
    path: 'admin',
    loadComponent: () => import('./features/admin/admin-page').then((m) => m.AdminPage),
  },
  {
    path: 'admin/health',
    loadComponent: () =>
      import('./features/system-health/system-health-page').then((m) => m.SystemHealthPage),
  },
  {
    path: 'admin/audit',
    loadComponent: () => import('./features/audit/audit-page').then((m) => m.AuditPage),
  },
  {
    path: 'admin/ai-explainer',
    loadComponent: () =>
      import('./features/ai-explainer/ai-explainer-page').then((m) => m.AiExplainerPage),
  },
  {
    path: 'admin/settings',
    loadComponent: () => import('./features/settings/settings-page').then((m) => m.SettingsPage),
  },
  { path: 'system-health', redirectTo: 'admin/health' },
  { path: 'audit', redirectTo: 'admin/audit' },
  { path: 'ai-explainer', redirectTo: 'admin/ai-explainer' },
  { path: 'settings', redirectTo: 'admin/settings' },
  { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
  {
    path: '**',
    loadComponent: () => import('./features/not-found/not-found-page').then((m) => m.NotFoundPage),
  },
];
