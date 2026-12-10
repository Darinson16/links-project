import type { BaseResponse } from "./base";

export interface Link {
  id: number;
  name: string;
  linkUrl: string;
  categoryId: number;
}

export interface CreateOrUpdateLinkRequest {
  name: string;
  linkUrl: string;
  categoryId: number;
}

export type LinkResponse = BaseResponse<Link[]>;
export type LinkCreateResponse = BaseResponse<{ id: number }>;
export type LinkUpdateResponse = BaseResponse<Link>;
export type LinkDeleteResponse = BaseResponse<{ LinkId: number }>;
