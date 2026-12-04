export class BaseService {
  constructor(repository) {
    this.repository = repository;
  }

  async getAll() {
    return await this.repository.getAll();
  }

  async create(body) {
    return this.repository.create(body);
  }

  async update(id, body) {
    return this.repository.update(id, body);
  }

  async delete(id) {
    return this.repository.delete(id);
  }
}
