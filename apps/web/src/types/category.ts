import type { BaseResponse } from "./base";

export interface Category {
  id: number;
  name: string;
}

export interface CreateOrUpdateCategoryRequest {
  name: string;
}

export type CategoryResponse = BaseResponse<Category[]>;
export type CategoryCreateResponse = BaseResponse<{ id: number }>;
export type CategoryUpdateResponse = BaseResponse<Category>;
export type CategoryDeleteResponse = BaseResponse<{ CategoryId: number }>;
