import { mutate } from "swr";
import useSWRMutation from "swr/mutation";
import { queryKeys } from "@/config/queryKeys";
import { linkService } from "@/https/service/linkService";
import type { LinkDeleteResponse } from "@/types/link";

export function useDeleteLink() {
  return useSWRMutation<LinkDeleteResponse, Error, string, number>(
    queryKeys.links,
    (_key, { arg }) => linkService.delete(arg),
    {
      onSuccess: () => void mutate(queryKeys.links),
    },
  );
}
