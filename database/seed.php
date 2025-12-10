import sys
import time
import random
from faker import Faker
import psycopg2 # PostgreSQL
import mysql.connector # MySQL
from pymongo import MongoClient # MongoDB
from uuid import uuid4 # Untuk membuat UUID

# --- KONFIGURASI ---
BATCH_SIZE = 1000       # Masukkan 1000 data sekaligus
USER_COUNT = 100000     # 100 ribu users
ITEM_COUNT = 1000000    # 1 juta items
REVIEW_COUNT = 1000000  # 1 juta reviews (hanya MongoDB)

# Ganti password ini sesuai dengan instalasi lokal Anda
PG_CONFIG = {
    'dbname': 'skripsi',
    'user': 'postgres',
    'password': '1',
    'host': 'localhost',
    'port': '5433'
}
MY_CONFIG = {
    'database': 'skripsi',
    'user': 'root',
    'password': '1',
    'host': 'localhost',
    'port': '3307'
}
MONGO_CONFIG = {
    'uri': 'mongodb://localhost:27017/',
    'dbname': 'skripsi'
}
# --- AKHIR KONFIGURASI ---


# --- Inisialisasi Global ---
fake = Faker()
categories = ['electronics', 'books', 'clothing', 'food', 'sports', 'home']
# KOSONGKAN user_ids, kita akan isi dari DB nanti
user_ids = [] 
item_ids_sample = []

def clear_databases(pg_conn, my_conn, mongo_db):
    """Menghapus semua data lama dari semua database."""
    print("Membersihkan database lama...")
    
    # PostgreSQL
    with pg_conn.cursor() as cursor:
        cursor.execute("TRUNCATE TABLE items, users, logs RESTART IDENTITY CASCADE;")
        pg_conn.commit()

    # MySQL
    with my_conn.cursor() as cursor:
        cursor.execute("SET FOREIGN_KEY_CHECKS = 0;")
        cursor.execute("TRUNCATE TABLE items;")
        cursor.execute("TRUNCATE TABLE users;")
        cursor.execute("TRUNCATE TABLE logs;")
        cursor.execute("SET FOREIGN_KEY_CHECKS = 1;")
        my_conn.commit()
        
    # MongoDB
    mongo_db.items.drop()
    mongo_db.users.drop()
    mongo_db.reviews.drop()
    mongo_db.logs.drop()
    
    print("Database bersih.")

def insert_batch_sql(cursor, query, data_batch):
    """Helper untuk eksekusi batch SQL (MySQL & PostgreSQL)"""
    try:
        cursor.executemany(query, data_batch)
    except Exception as e:
        # Kita akan tangani error duplikat dengan lebih baik di seed_users
        print(f"\nError SQL batch (mungkin duplikat, akan dicoba lagi): {e}")
        # Kembalikan False jika gagal
        return False
    return True


def seed_users(pg_conn, my_conn, mongo_db):
    """
    Membuat 100.000 users di semua 3 database.
    (VERSI PERBAIKAN DENGAN FAKER.UNIQUE)
    """
    print(f"Membuat {USER_COUNT} users...")
    start_time = time.time()
    
    pg_cursor = pg_conn.cursor()
    my_cursor = my_conn.cursor()
    mongo_users = mongo_db.users
    
    pg_query = "INSERT INTO users (id, username) VALUES (%s, %s)"
    my_query = "INSERT INTO users (id, username) VALUES (%s, %s)"
    
    users_batch = []
    mongo_batch = []
    
    # Kosongkan daftar unik faker setiap kali skrip dijalankan
    fake.unique.clear() 
    
    for i in range(USER_COUNT):
        user_id = str(uuid4())
        
        # --- FIX: Gunakan .unique untuk menghindari duplikat username ---
        try:
            username = fake.unique.user_name()
        except Exception:
            # Jika faker kehabisan ide (sangat jarang), tambahkan angka
            username = f"{fake.user_name()}_{i}"
        # -------------------------------------------------------------
        
        users_batch.append((user_id, username))
        mongo_batch.append({'_id': user_id, 'username': username})
        
        if len(users_batch) == BATCH_SIZE:
            # Masukkan batch
            insert_batch_sql(pg_cursor, pg_query, users_batch)
            insert_batch_sql(my_cursor, my_query, users_batch)
            mongo_users.insert_many(mongo_batch)
            
            # Commit per batch
            pg_conn.commit()
            my_conn.commit()
            
            # Reset batch
            users_batch = []
            mongo_batch = []
            print(f"  ... {i+1} users dibuat ...")

    # Masukkan sisa batch terakhir
    if users_batch:
        insert_batch_sql(pg_cursor, pg_query, users_batch)
        insert_batch_sql(my_cursor, my_query, users_batch)
        mongo_users.insert_many(mongo_batch)
        
        # Commit sisa batch terakhir
        pg_conn.commit()
        my_conn.commit()
        
    pg_cursor.close()
    my_cursor.close()
    
    end_time = time.time()
    # Jangan tampilkan jumlah user_ids, karena kita belum mengisinya
    print(f"Selesai seeding {USER_COUNT} users dalam {end_time - start_time:.2f} detik.\n")


def seed_items(pg_conn, my_conn, mongo_db):
    """Membuat 1 Juta items di semua 3 database."""
    
    # --- FIX: Cek apakah user_ids sudah terisi ---
    if not user_ids:
        print("ERROR: Daftar user_ids kosong. Tidak bisa membuat items.")
        return
    # ---------------------------------------------

    print(f"Membuat {ITEM_COUNT} items (ini akan lama)...")
    start_time = time.time()
    
    pg_cursor = pg_conn.cursor()
    my_cursor = my_conn.cursor()
    mongo_items = mongo_db.items
    
    pg_query = "INSERT INTO items (id, name, price, category, user_id) VALUES (%s, %s, %s, %s, %s)"
    my_query = "INSERT INTO items (id, name, price, category, user_id) VALUES (%s, %s, %s, %s, %s)"
    
    items_batch_sql = []
    items_batch_mongo = []
    
    for i in range(ITEM_COUNT):
        item_id = str(uuid4())
        
        # Ambil 10.000 ID item pertama untuk sampel reviews
        if i < 10000:
            item_ids_sample.append(item_id)
            
        # --- FIX: Ambil user_id dari daftar global (yang sudah divalidasi) ---
        valid_user_id = random.choice(user_ids)
        # --------------------------------------------------------------------

        data_sql = (
            item_id,
            fake.word(), # name
            round(random.uniform(10.0, 2000.0), 2), # price
            random.choice(categories), # category
            valid_user_id # user_id
        )
        items_batch_sql.append(data_sql)
        
        data_mongo = {
            '_id': item_id,
            'name': data_sql[1],
            'price': data_sql[2],
            'category': data_sql[3],
            'user_id': data_sql[4]
        }
        items_batch_mongo.append(data_mongo)
        
        if len(items_batch_sql) == BATCH_SIZE:
            insert_batch_sql(pg_cursor, pg_query, items_batch_sql)
            insert_batch_sql(my_cursor, my_query, items_batch_sql)
            mongo_items.insert_many(items_batch_mongo)
            
            # Commit per batch
            pg_conn.commit()
            my_conn.commit()
            
            items_batch_sql = []
            items_batch_mongo = []
            
            if (i + 1) % 100000 == 0:
                print(f"  ... {i+1} items dibuat ...")

    # Masukkan sisa batch terakhir
    if items_batch_sql:
        insert_batch_sql(pg_cursor, pg_query, items_batch_sql)
        insert_batch_sql(my_cursor, my_query, items_batch_sql)
        mongo_items.insert_many(items_batch_mongo)
        
    pg_conn.commit()
    my_conn.commit()
    pg_cursor.close()
    my_cursor.close()
    
    end_time = time.time()
    print(f"Selesai membuat {ITEM_COUNT} items dalam {end_time - start_time:.2f} detik.\n")

def seed_reviews(mongo_db):
    """Membuat 1 Juta reviews (HANYA MongoDB)."""
    if not item_ids_sample:
        print("Tidak ada item ID sampel, tidak bisa membuat reviews.")
        return
        
    print(f"Membuat {REVIEW_COUNT} reviews (MongoDB)...")
    start_time = time.time()
    
    mongo_reviews = mongo_db.reviews
    reviews_batch = []
    
    for i in range(REVIEW_COUNT):
        review = {
            'product_id': random.choice(item_ids_sample),
            'rating': random.randint(1, 5),
            'comment': fake.sentence()
        }
        reviews_batch.append(review)
        
        if len(reviews_batch) == BATCH_SIZE:
            mongo_reviews.insert_many(reviews_batch)
            reviews_batch = []
            
            if (i + 1) % 100000 == 0:
                print(f"  ... {i+1} reviews dibuat ...")
                
    # Masukkan sisa batch terakhir
    if reviews_batch:
        mongo_reviews.insert_many(reviews_batch)
        
    end_time = time.time()
    print(f"Selesai membuat {REVIEW_COUNT} reviews dalam {end_time - start_time:.2f} detik.\n")

def main():
    """Fungsi utama untuk menjalankan seluruh proses seeder."""
    global user_ids # Nyatakan bahwa kita akan mengubah variabel global
    
    try:
        # 1. Koneksi
        print("Menghubungkan ke database...")
        pg_conn = psycopg2.connect(**PG_CONFIG)
        my_conn = mysql.connector.connect(**MY_CONFIG)
        mongo_client = MongoClient(MONGO_CONFIG['uri'])
        mongo_db = mongo_client[MONGO_CONFIG['dbname']]
        print("Semua koneksi berhasil.")

        # 2. Hapus data lama
        clear_databases(pg_conn, my_conn, mongo_db)
        
        # 3. Buat Users
        seed_users(pg_conn, my_conn, mongo_db)
        
        # --- FIX: Ambil ID user yang BENAR-BENAR ADA di DB ---
        print("Mengambil daftar user ID yang valid dari database...")
        with pg_conn.cursor() as cursor:
            cursor.execute("SELECT id FROM users;")
            user_id_rows = cursor.fetchall()
            # Ubah dari [(id1,), (id2,)] menjadi [id1, id2]
            user_ids = [row[0] for row in user_id_rows] 
        print(f"Berhasil mengambil {len(user_ids)} ID user yang valid.")
        # ----------------------------------------------------
        
        # 4. Buat Items
        seed_items(pg_conn, my_conn, mongo_db)
        
        # 5. Buat Reviews (hanya MongoDB)
        seed_reviews(mongo_db)
        
        print("\n--- PROSES SEEDING SELESAI! ---")

    except psycopg2.Error as e:
        print(f"\n[ERROR PostgreSQL]: {e}")
    except mysql.connector.Error as e:
        print(f"\n[ERROR MySQL]: {e}")
    except Exception as e:
        print(f"\n[ERROR]: {e}")
    finally:
        # 6. Tutup semua koneksi
        if 'pg_conn' in locals() and pg_conn:
            pg_conn.close()
        if 'my_conn' in locals() and my_conn:
            my_conn.close()
        if 'mongo_client' in locals() and mongo_client:
            mongo_client.close()
        print("Semua koneksi ditutup.")

# --- JALANKAN SKRIP ---
if __name__ == "__main__":
    main()