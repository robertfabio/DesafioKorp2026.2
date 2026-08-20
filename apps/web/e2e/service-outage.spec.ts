import { execFile } from 'node:child_process';
import { resolve } from 'node:path';
import { promisify } from 'node:util';

import { expect, test } from '@playwright/test';

const runFile = promisify(execFile);
const projectRoot = resolve(process.cwd(), '../..');

test('mantém a nota aberta e conclui após uma indisponibilidade real do Inventory', async ({
  page,
}) => {
  test.setTimeout(120_000);
  test.skip(
    process.env['PLAYWRIGHT_REAL_OUTAGE'] !== '1',
    'O cenário altera a stack Docker e é habilitado explicitamente na integração.',
  );

  const code = `E2E-OUTAGE-${Date.now()}`;
  await page.goto('/products');
  await page.getByLabel('Código').fill(code);
  await page.getByLabel('Descrição').fill('Produto para recuperação real');
  await page.getByLabel('Saldo inicial').fill('5');
  await page.getByRole('button', { name: 'Cadastrar produto' }).click();
  await expect(
    page.getByRole('row').filter({ has: page.getByText(code, { exact: true }) }),
  ).toBeVisible({ timeout: 15_000 });

  await page.goto('/invoices/new');
  await page.getByRole('button', { name: 'Criar nota aberta' }).click();
  const productOption = page.getByLabel('Produto').locator('option').filter({ hasText: code });
  const productId = await productOption.getAttribute('value');
  expect(productId).toBeTruthy();
  await page.getByLabel('Produto').selectOption(productId!);
  await page.getByLabel('Quantidade').fill('2');
  await page.getByRole('button', { name: 'Adicionar item' }).click();
  await page.getByRole('button', { name: 'Revisar nota' }).click();

  let inventoryStopped = false;
  try {
    await dockerCompose('stop', 'inventory-api');
    inventoryStopped = true;

    await page.getByTestId('close-invoice').click();
    await expect(page.getByText('Fechamento não concluído')).toBeVisible();
    await expect(page.getByText(/Inventory está temporariamente indisponível/)).toBeVisible();
    await expect(page.getByText('● ABERTA', { exact: true })).toBeVisible();
    await expect(page.getByTestId('close-invoice')).toContainText('Tentar novamente');
  } finally {
    if (inventoryStopped) {
      await dockerCompose('start', 'inventory-api');
    }
  }

  await expect
    .poll(async () => {
      try {
        return (await page.request.get('/api/inventory/v1/products')).status();
      } catch {
        return 0;
      }
    })
    .toBe(200);

  await page.getByTestId('close-invoice').click();
  await expect(page.getByText('Documento pronto para impressão')).toBeVisible();
  await expect(page.getByText('✓ FECHADA')).toBeVisible();

  await page.goto('/products');
  const productRow = page.getByRole('row').filter({ has: page.getByText(code, { exact: true }) });
  await expect(productRow.getByRole('cell').last()).toHaveText('3');
});

async function dockerCompose(...args: string[]): Promise<void> {
  await runFile('docker', ['compose', ...args], { cwd: projectRoot, windowsHide: true });
}
