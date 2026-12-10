import { BASE_URL } from "../../config/config";
import type {
  CreateOrUpdateLinkRequest,
  LinkCreateResponse,
  LinkDeleteResponse,
  LinkResponse,
  LinkUpdateResponse,
} from "../../types/link";
import { BaseRepository } from "./baseRepository";

export const linkRepository = new BaseRepository<
  LinkResponse,
  LinkCreateResponse,
  LinkUpdateResponse,
  LinkDeleteResponse,
  CreateOrUpdateLinkRequest
>(`${BASE_URL}/links`);
