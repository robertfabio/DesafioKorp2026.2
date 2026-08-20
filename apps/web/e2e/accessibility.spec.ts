import AxeBuilder from '@axe-core/playwright';
import { expect, test, type APIRequestContext, type Page } from '@playwright/test';

const primaryRoutes = [
  { path: '/dashboard', heading: 'Bom trabalho.' },
  { path: '/products', heading: 'Produtos' },
  { path: '/invoices', heading: 'Notas fiscais' },
  { path: '/invoices/new', heading: 'Emissão simplificada' },
  { path: '/operations', heading: 'Operações de fechamento' },
  { path: '/admin', heading: 'Administração' },
  { path: '/admin/health', heading: 'Saúde do sistema' },
  { path: '/admin/settings', heading: 'Ambiente' },
] as const;

test.describe('WCAG A/AA accessibility', () => {
  for (const route of primaryRoutes) {
    test(`${route.path} has no detectable violations`, async ({ page }) => {
      await page.goto(route.path);
      await expect(page.getByRole('heading', { name: route.heading, exact: true })).toBeVisible();

      await expectAccessible(page, route.path);
    });
  }

  test('product and invoice details and the printed document have no detectable violations', async ({
    page,
    request,
  }) => {
    const fixture = await createClosedInvoice(request);

    await page.goto(`/products/${fixture.productId}`);
    await expect(
      page.getByRole('heading', { name: fixture.productCode, exact: true }),
    ).toBeVisible();
    await expectAccessible(page, 'product details');

    await page.goto(`/invoices/${fixture.invoiceId}`);
    await expect(page.getByText('Documento pronto para impressão')).toBeVisible();
    await expectAccessible(page, 'closed invoice details');

    await page.goto(`/print/invoices/${fixture.invoiceId}`);
    await expect(page.getByText('SEM VALOR FISCAL')).toBeVisible();
    await expectAccessible(page, 'printed document');
  });
});

async function expectAccessible(page: Page, context: string): Promise<void> {
  const results = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'])
    .analyze();

  const violations = results.violations.map((violation) => ({
    id: violation.id,
    impact: violation.impact,
    help: violation.help,
    targets: violation.nodes.flatMap((node) => node.target),
  }));

  expect(violations, `Accessibility violations in ${context}`).toEqual([]);
}

async function createClosedInvoice(request: APIRequestContext): Promise<{
  productId: string;
  productCode: string;
  invoiceId: string;
}> {
  const productCode = `A11Y-${Date.now()}`;
  const productResponse = await request.post('/api/inventory/v1/products', {
    data: {
      code: productCode,
      description: 'Produto para validação de acessibilidade',
      initialBalance: 10,
    },
  });
  expect(productResponse.ok()).toBeTruthy();
  const product = (await productResponse.json()) as { id: string };

  const invoiceResponse = await request.post('/api/billing/v1/invoices');
  expect(invoiceResponse.ok()).toBeTruthy();
  const invoice = (await invoiceResponse.json()) as { id: string };

  const itemResponse = await request.post(`/api/billing/v1/invoices/${invoice.id}/items`, {
    data: { productId: product.id, quantity: 2 },
  });
  expect(itemResponse.ok()).toBeTruthy();

  const closeResponse = await request.post(`/api/billing/v1/invoices/${invoice.id}/close`);
  expect(closeResponse.ok()).toBeTruthy();

  return { productId: product.id, productCode, invoiceId: invoice.id };
}
