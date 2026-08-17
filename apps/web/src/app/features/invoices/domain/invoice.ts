export type InvoiceStatus = 'OPEN' | 'CLOSED';

export interface InvoiceItem {
  readonly productId: string;
  readonly productCode: string;
  readonly description: string;
  readonly quantity: number;
}

export interface Invoice {
  readonly id: string;
  readonly number: number;
  readonly status: InvoiceStatus;
  readonly items: readonly InvoiceItem[];
}
