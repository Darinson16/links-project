import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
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
  >(
    queryKeys.links,
    (_key, { arg }) => linkService.create(arg),
    {
      onSuccess: () => void mutate(queryKeys.links),
    },
  );
}
