import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
import toast from "react-hot-toast";
import { queryKeys } from "@/config/queryKeys";
import { linkService } from "@/https/service/linkService";
import type {
  CreateOrUpdateLinkRequest,
  LinkUpdateResponse,
} from "@/types/link";

type UpdateLinkArg = {
  id: number;
  body: CreateOrUpdateLinkRequest;
};

export function useUpdateLink() {
  return useSWRMutation<LinkUpdateResponse, Error, string, UpdateLinkArg>(
    queryKeys.links,
    (_key, { arg }) => linkService.update(arg.id, arg.body),
    {
      onSuccess: (data) => {
        void mutate(queryKeys.links);
        toast.success(data.message);
      },
      onError: (error) => toast.error(error.message),
    },
  );
}
