export class BaseRepository {
  constructor(baseUrl) {
    this.baseUrl = baseUrl;
  }

  async getAll() {
    try {
      const response = await fetch(this.baseUrl);
      if (!response.ok) {
        throw new Error(error);
      }

      const data = await response.json();
      return data;
    } catch (error) {
      console.log(error);
      throw new Error(error);
    }
  }

  async create(body) {
    try {
      const response = await fetch(this.baseUrl, { method: "POST", body });
      if (!response.ok) {
        throw new Error(error);
      }

      const dataId = await response.json();
      return dataId;
    } catch (error) {
      console.log(error);
      throw new Error(error);
    }
  }

  async update(id, body) {
    try {
      const response = await fetch(`${this.baseUrl}/${id}`, {
        method: "PUT",
        body,
      });
      if (!response.ok) {
        throw new Error(error);
      }

      const data = await response.json();
      return data;
    } catch (error) {
      console.log(error);
      throw new Error(error);
    }
  }

  async delete(id) {
    try {
      const response = await fetch(`${this.baseUrl}/${id}`, {
        method: "DELETE",
      });
      if (!response.ok) {
        throw new Error(error);
      }

      const dataId = await response.json();
      return dataId;
    } catch (error) {
      console.log(error);
      throw new Error(error);
    }
  }
}
