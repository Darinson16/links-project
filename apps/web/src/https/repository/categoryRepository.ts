import { BASE_URL } from "../../config/config";
import type {
  CategoryCreateResponse,
  CategoryDeleteResponse,
  CategoryResponse,
  CategoryUpdateResponse,
  CreateOrUpdateCategoryRequest,
} from "../../types/category";
import { BaseRepository } from "./baseRepository";

export const categoryRepository = new BaseRepository<
  CategoryResponse,
  CategoryCreateResponse,
  CategoryUpdateResponse,
  CategoryDeleteResponse,
  CreateOrUpdateCategoryRequest
>(`${BASE_URL}/categories`);
