import type { Repository } from "@/types/base";

export class BaseService<TGetAll, TCreate, TUpdate, TDelete, TBody> {
  private readonly repository: Repository<
    TGetAll,
    TCreate,
    TUpdate,
    TDelete,
    TBody
  >;

  constructor(
    repository: Repository<TGetAll, TCreate, TUpdate, TDelete, TBody>,
  ) {
    this.repository = repository;
  }

  async getAll(): Promise<TGetAll> {
    return this.repository.getAll();
  }

  async create(body: TBody): Promise<TCreate> {
    return this.repository.create(body);
  }

  async update(id: number, body: TBody): Promise<TUpdate> {
    return this.repository.update(id, body);
  }

  async delete(id: number): Promise<TDelete> {
    return this.repository.delete(id);
  }
}
