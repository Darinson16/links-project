import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
import toast from "react-hot-toast";
import { queryKeys } from "@/config/queryKeys";
import { categoryService } from "@/https/service/categoryService";
import type { CategoryDeleteResponse } from "@/types/category";

export function useDeleteCategory() {
  return useSWRMutation<CategoryDeleteResponse, Error, string, number>(
    queryKeys.categories,
    (_key, { arg }) => categoryService.delete(arg),
    {
      onSuccess: (data) => {
        void mutate(queryKeys.categories);
        toast.success(data.message);
      },
      onError: (error) => toast.error(error.message),
    },
  );
}
