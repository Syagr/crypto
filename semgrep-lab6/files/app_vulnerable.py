from flask import Flask, request
import sqlite3
import subprocess
import hashlib

app = Flask(__name__)

API_TOKEN = "training-token-123456"


@app.get("/search")
def search():
    q = request.args.get("q", "")
    db = sqlite3.connect("lab.db")
    return str(db.execute(f"SELECT id,name FROM users WHERE name = '{q}'").fetchall())


@app.get("/ping")
def ping():
    host = request.args.get("host", "127.0.0.1")
    return subprocess.check_output("ping -c 1 " + host, shell=True, text=True)


def password_digest(password):
    return hashlib.md5(password.encode()).hexdigest()
