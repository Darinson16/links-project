import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
import toast from "react-hot-toast";
import { queryKeys } from "@/config/queryKeys";
import { categoryService } from "@/https/service/categoryService";
import type {
  CategoryUpdateResponse,
  CreateOrUpdateCategoryRequest,
} from "@/types/category";

type UpdateCategoryArg = {
  id: number;
  body: CreateOrUpdateCategoryRequest;
};

export function useUpdateCategory() {
  return useSWRMutation<
    CategoryUpdateResponse,
    Error,
    string,
    UpdateCategoryArg
  >(
    queryKeys.categories,
    (_key, { arg }) => categoryService.update(arg.id, arg.body),
    {
      onSuccess: (data) => {
        void mutate(queryKeys.categories);
        toast.success(data.message);
      },
      onError: (error) => toast.error(error.message),
    },
  );
}
