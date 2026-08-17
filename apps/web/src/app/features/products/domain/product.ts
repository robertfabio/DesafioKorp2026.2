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
