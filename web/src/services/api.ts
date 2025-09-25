import axios from 'axios';
import { Product } from '../types/Product';

const API_BASE_URL = 'http://127.0.0.1:8090';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export interface PocketBaseResponse<T> {
  page: number;
  perPage: number;
  totalItems: number;
  totalPages: number;
  items: T[];
}

export const productService = {
  async getProducts(): Promise<Product[]> {
    try {
      const response = await api.get<PocketBaseResponse<Product>>('/api/collections/products/records');
      return response.data.items;
    } catch (error) {
      console.error('Error fetching products:', error);
      throw error;
    }
  },
};

export default api;