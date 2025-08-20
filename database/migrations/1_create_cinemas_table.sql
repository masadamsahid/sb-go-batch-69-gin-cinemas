-- Mohon dieksekusi secara manual di DB client 🙏
CREATE TABLE IF NOT EXISTS bioskops (
  id SERIAL PRIMARY KEY,
  nama VARCHAR(255) NOT NULL,
  lokasi TEXT,
  rating DECIMAL,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
)