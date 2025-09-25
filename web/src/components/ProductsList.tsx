import React, { useEffect, useState } from 'react';
import { productService } from '../services/api';
import { Product } from '../types/Product';
import './ProductsList.css';

const ProductsList: React.FC = () => {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchProducts = async () => {
      try {
        setLoading(true);
        const fetchedProducts = await productService.getProducts();
        console.log('Fetched products:', fetchedProducts); // Debug log
        setProducts(fetchedProducts);
        setError(null);
      } catch (err) {
        setError('Failed to fetch products. Make sure the PocketBase server is running.');
        console.error('Error fetching products:', err);
      } finally {
        setLoading(false);
      }
    };

    fetchProducts();
  }, []);

  if (loading) {
    return (
      <div className="products-container">
        <div className="loading">Loading products...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="products-container">
        <div className="error">{error}</div>
      </div>
    );
  }

  return (
    <div className="products-container">
      <h1>Products</h1>
      {products.length === 0 ? (
        <div className="no-products">No products found.</div>
      ) : (
        <div className="products-grid">
          {products.map((product) => (
            <div key={product.id} className="product-card">
              <div className="product-header">
                <h3 className="product-name">{product.name}</h3>
                <span className="product-total">{product.total}</span>
              </div>
              <p className="product-description">{product.description}</p>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default ProductsList;