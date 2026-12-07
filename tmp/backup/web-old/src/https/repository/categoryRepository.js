import { BASE_URL } from "../../config/config";
import { BaseRepository } from "./baseRepository";

export const categoryRepository = new BaseRepository(`${BASE_URL}/categories`);
