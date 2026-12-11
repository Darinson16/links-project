import useSWR from "swr";
import { queryKeys } from "@/config/queryKeys";
import { categoryService } from "@/https/service/categoryService";
import type { CategoryResponse } from "@/types/category";

export function useGetAllCategories() {
  return useSWR<CategoryResponse>(queryKeys.categories, () =>
    categoryService.getAll(),
  );
}
