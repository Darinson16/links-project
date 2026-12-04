import { categoryRepository } from "../repository/categoryRepository";
import { BaseService } from "./baseService";

export const categoryService = new BaseService(categoryRepository);
