import type { Repository } from "@/types/base";

export class BaseRepository<
  TGetAll,
  TCreate,
  TUpdate,
  TDelete,
  TBody,
> implements Repository<TGetAll, TCreate, TUpdate, TDelete, TBody> {
  private readonly baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  async getAll(): Promise<TGetAll> {
    try {
      const response = await fetch(this.baseUrl);
      return await this.parseResponse<TGetAll>(response);
    } catch (error) {
      console.error(error);
      throw this.toError(error);
    }
  }

  async create(body: TBody): Promise<TCreate> {
    try {
      const response = await fetch(this.baseUrl, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });
      return await this.parseResponse<TCreate>(response);
    } catch (error) {
      console.error(error);
      throw this.toError(error);
    }
  }

  async update(id: number, body: TBody): Promise<TUpdate> {
    try {
      const response = await fetch(`${this.baseUrl}/${id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });
      return await this.parseResponse<TUpdate>(response);
    } catch (error) {
      console.error(error);
      throw this.toError(error);
    }
  }

  async delete(id: number): Promise<TDelete> {
    try {
      const response = await fetch(`${this.baseUrl}/${id}`, {
        method: "DELETE",
      });
      return await this.parseResponse<TDelete>(response);
    } catch (error) {
      console.error(error);
      throw this.toError(error);
    }
  }

  private async parseResponse<R>(response: Response): Promise<R> {
    if (!response.ok) {
      throw new Error(
        `Request failed with status ${response.status} ${response.statusText}`,
      );
    }

    return (await response.json()) as R;
  }

  private toError(error: unknown): Error {
    return error instanceof Error ? error : new Error(String(error));
  }
}
