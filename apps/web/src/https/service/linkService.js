import { linkRepository } from "../repository/linkRepository";
import { BaseService } from "./baseService";

export const linkService = new BaseService(linkRepository);
