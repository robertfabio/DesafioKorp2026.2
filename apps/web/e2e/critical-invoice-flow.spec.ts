import { expect, test, type Page } from '@playwright/test';

test('recupera uma falha, fecha a nota, imprime e confirma a baixa', async ({ page }) => {
  const code = `E2E-${Date.now()}`;
  const description = 'Produto da jornada crítica';

  await page.goto('/products');
  await page.getByLabel('Código').fill(code);
  await page.getByLabel('Descrição').fill(description);
  await page.getByLabel('Saldo inicial').fill('10');
  await page.getByRole('button', { name: 'Cadastrar produto' }).click();
  const createdProductRow = page
    .getByRole('row')
    .filter({ has: page.getByText(code, { exact: true }) });
  await expect(createdProductRow.getByRole('cell').last()).toHaveText('10', { timeout: 15_000 });

  await page.goto('/invoices/new');
  await page.getByRole('button', { name: 'Criar nota aberta' }).click();
  const productOption = page.getByLabel('Produto').locator('option').filter({ hasText: code });
  const productId = await productOption.getAttribute('value');
  expect(productId).toBeTruthy();
  await page.getByLabel('Produto').selectOption(productId!);
  await page.getByLabel('Quantidade').fill('2');
  await page.getByRole('button', { name: 'Adicionar item' }).click();
  await expect(page.locator('aside article').filter({ hasText: code })).toBeVisible();
  await page.getByRole('button', { name: 'Revisar nota' }).click();

  let closeAttempts = 0;
  await page.route('**/api/billing/v1/invoices/*/close', async (route) => {
    closeAttempts++;
    await new Promise((resolve) => setTimeout(resolve, 250));
    if (closeAttempts === 1) {
      await route.fulfill({
        status: 503,
        contentType: 'application/problem+json',
        body: JSON.stringify({
          type: 'INVENTORY_UNAVAILABLE',
          title: 'Estoque temporariamente indisponível',
          status: 503,
          retryable: true,
        }),
      });
      return;
    }
    await route.continue();
  });
  await page.getByTestId('close-invoice').click();
  await expect(page.getByText('Processando fechamento')).toBeVisible();
  await expect(page.getByText('Fechamento não concluído')).toBeVisible();
  await expect(page.getByTestId('close-invoice')).toContainText('Tentar novamente');

  await page.getByTestId('close-invoice').click();
  await expect(page.getByText('Processando fechamento')).toBeVisible();
  await expect(page.getByText('Documento pronto para impressão')).toBeVisible();
  await expect(page.getByText('✓ FECHADA')).toBeVisible();
  expect(closeAttempts).toBe(2);

  await page.getByTestId('print-invoice').click();
  await expect(page.getByText('SEM VALOR FISCAL')).toBeVisible();
  await expect(page.getByTestId('print-document')).toBeVisible();

  await page.goto('/products');
  const updatedProductRow = page
    .getByRole('row')
    .filter({ has: page.getByText(code, { exact: true }) });
  await expect(updatedProductRow.getByRole('cell').last()).toHaveText('8');
});

test('rejeita falta de estoque e desfaz toda a baixa de múltiplos itens', async ({ page }) => {
  const runId = Date.now();
  const availableCode = `E2E-OK-${runId}`;
  const insufficientCode = `E2E-LOW-${runId}`;
  await registerProduct(page, availableCode, 'Produto com saldo', '10');
  await registerProduct(page, insufficientCode, 'Produto sem saldo suficiente', '1');

  await page.goto('/invoices/new');
  await page.getByRole('button', { name: 'Criar nota aberta' }).click();
  await addInvoiceItem(page, availableCode, '2');
  await addInvoiceItem(page, insufficientCode, '2');
  await page.getByRole('button', { name: 'Revisar nota' }).click();

  await page.getByTestId('close-invoice').click();

  await expect(page.getByText('Fechamento não concluído')).toBeVisible();
  await expect(page.getByText(/Nenhuma baixa foi realizada/)).toBeVisible();
  await expect(page.getByTestId('close-invoice')).toBeDisabled();

  await page.goto('/products');
  await expect(productRow(page, availableCode).getByRole('cell').last()).toHaveText('10');
  await expect(productRow(page, insufficientCode).getByRole('cell').last()).toHaveText('1');
});

async function registerProduct(
  page: Page,
  code: string,
  description: string,
  balance: string,
): Promise<void> {
  await page.goto('/products');
  await page.getByLabel('Código').fill(code);
  await page.getByLabel('Descrição').fill(description);
  await page.getByLabel('Saldo inicial').fill(balance);
  await page.getByRole('button', { name: 'Cadastrar produto' }).click();
  await expect(productRow(page, code)).toBeVisible({ timeout: 15_000 });
}

async function addInvoiceItem(page: Page, productCode: string, quantity: string): Promise<void> {
  const option = page.getByLabel('Produto').locator('option').filter({ hasText: productCode });
  const productId = await option.getAttribute('value');
  expect(productId).toBeTruthy();
  await page.getByLabel('Produto').selectOption(productId!);
  await page.getByLabel('Quantidade').fill(quantity);
  await page.getByRole('button', { name: 'Adicionar item' }).click();
  await expect(page.locator('aside article').filter({ hasText: productCode })).toBeVisible();
}

function productRow(page: Page, code: string) {
  return page.getByRole('row').filter({ has: page.getByText(code, { exact: true }) });
}
