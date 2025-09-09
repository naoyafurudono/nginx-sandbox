# nginx-sandbox

nginxの設定を試せるローカル環境です。

## 使い方

```sh
# docker compose によってnginxとバックエンドである httpbin を起動します
make start
```

バックエンドはのdockerイメージは kennethreitz/httpbin です。

## 設定更新の適用

nginxの設定ファイルを更新した後は、以下のコマンドでnginxにリロードさせられます

```sh
make reload
```

## ログの確認

```sh
# nginx と httpbin 両方のログをリアルタイムで確認
make logs

# nginxのログのみ確認
make logs-nginx

# httpbinのログのみ確認
make logs-httpbin
```

nginxのログファイルは `./logs` ディレクトリに保存されます:

- `./logs/access.log` - アクセスログ
- `./logs/error.log` - エラーログ
