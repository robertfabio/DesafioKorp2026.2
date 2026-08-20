export interface Product {
  readonly id: string;
  readonly code: string;
  readonly description: string;
  readonly balance: number;
}

export interface CreateProductRequest {
  readonly code: string;
  readonly description: string;
  readonly initialBalance: number;
}

export interface ProductPage {
  readonly items: readonly Product[];
  readonly page: number;
  readonly pageSize: number;
  readonly total: number;
}

export type StockMovementType = 'INITIAL' | 'OUT_INVOICE';
export type StockMovementDirection = 'IN' | 'OUT';

export interface StockMovement {
  readonly id: string;
  readonly productId: string;
  readonly type: StockMovementType;
  readonly direction: StockMovementDirection;
  readonly quantity: number;
  readonly delta: number;
  readonly balanceAfter: number;
  readonly referenceId: string | null;
  readonly occurredAt: string;
}

export interface StockMovementPage {
  readonly items: readonly StockMovement[];
  readonly page: number;
  readonly pageSize: number;
  readonly total: number;
}
