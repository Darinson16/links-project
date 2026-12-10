export interface BaseError {
  code: number;
  details: string;
}

export interface BaseResponse<T> {
  message: string;
  success: boolean;
  error?: BaseError;
  data?: T;
}

export interface Repository<TGetAll, TCreate, TUpdate, TDelete, TBody> {
  getAll(): Promise<TGetAll>;
  create(body: TBody): Promise<TCreate>;
  update(id: number, body: TBody): Promise<TUpdate>;
  delete(id: number): Promise<TDelete>;
}
