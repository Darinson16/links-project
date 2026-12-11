import useSWR from "swr";
import { queryKeys } from "@/config/queryKeys";
import { linkService } from "@/https/service/linkService";
import type { LinkResponse } from "@/types/link";

export function useGetAllLinks() {
  return useSWR<LinkResponse>(queryKeys.links, () => linkService.getAll());
}
