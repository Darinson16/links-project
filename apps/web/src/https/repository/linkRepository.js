import { BASE_URL } from "../../config/config";
import { BaseRepository } from "./baseRepository";

export const linkRepository = new BaseRepository(`${BASE_URL}/links`);
