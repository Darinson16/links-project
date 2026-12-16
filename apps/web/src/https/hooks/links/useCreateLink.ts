import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
import toast from "react-hot-toast";
import { queryKeys } from "@/config/queryKeys";
import { linkService } from "@/https/service/linkService";
import type {
  CreateOrUpdateLinkRequest,
  LinkCreateResponse,
} from "@/types/link";

export function useCreateLink() {
  return useSWRMutation<
    LinkCreateResponse,
    Error,
    string,
    CreateOrUpdateLinkRequest
  >(queryKeys.links, (_key, { arg }) => linkService.create(arg), {
    onSuccess: (data) => {
      void mutate(queryKeys.links);
      toast.success(data.message);
    },
    onError: (error) => toast.error(error.message),
  });
}
