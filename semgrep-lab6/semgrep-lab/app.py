from flask import Flask, request, abort
import ipaddress
import os
import sqlite3
import subprocess
import hashlib

app = Flask(__name__)

# Секрет не зберігається в коді: береться зі змінної оточення / secret manager
API_TOKEN = os.environ.get("API_TOKEN", "")


@app.get("/search")
def search():
    q = request.args.get("q", "")
    db = sqlite3.connect("lab.db")
    # Параметризований запит: дані передаються окремо від SQL
    rows = db.execute("SELECT id,name FROM users WHERE name = ?", (q,)).fetchall()
    return str(rows)


@app.get("/ping")
def ping():
    host = request.args.get("host", "127.0.0.1")
    # Allow-list: лише коректна IP-адреса
    try:
        ip = str(ipaddress.ip_address(host))
    except ValueError:
        abort(400)
    # Без shell=True: аргументи передаються списком, інтерпретатор shell не викликається
    return subprocess.run(["ping", "-c", "1", ip], capture_output=True, text=True, timeout=5).stdout


def password_digest(password, salt=None):
    # Повільна функція з сіллю замість MD5
    salt = salt or os.urandom(16)
    return salt.hex() + ":" + hashlib.pbkdf2_hmac("sha256", password.encode(), salt, 600_000).hex()
