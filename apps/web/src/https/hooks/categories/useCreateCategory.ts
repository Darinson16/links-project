import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
import toast from "react-hot-toast";
import { queryKeys } from "@/config/queryKeys";
import { categoryService } from "@/https/service/categoryService";
import type {
  CategoryCreateResponse,
  CreateOrUpdateCategoryRequest,
} from "@/types/category";

export function useCreateCategory() {
  return useSWRMutation<
    CategoryCreateResponse,
    Error,
    string,
    CreateOrUpdateCategoryRequest
  >(queryKeys.categories, (_key, { arg }) => categoryService.create(arg), {
    onSuccess: (data) => {
      void mutate(queryKeys.categories);
      toast.success(data.message);
    },
    onError: (error) => toast.error(error.message),
  });
}
