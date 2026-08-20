export type InvoiceStatus = 'OPEN' | 'CLOSED';
export type InvoiceProcessingStatus = 'IDLE' | 'PROCESSING' | 'FAILED' | 'COMPLETED';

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
  readonly processingStatus: InvoiceProcessingStatus;
  readonly items: readonly InvoiceItem[];
}

export interface InvoicePage {
  readonly items: readonly Invoice[];
  readonly page: number;
  readonly pageSize: number;
  readonly total: number;
}
