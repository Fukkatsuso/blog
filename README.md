# blog

[![Deploy](https://github.com/Fukkatsuso/blog/workflows/Deploy/badge.svg)](https://github.com/Fukkatsuso/blog/actions?query=workflow%3ADeploy)
[![Lint](https://github.com/Fukkatsuso/blog/workflows/Lint/badge.svg)](https://github.com/Fukkatsuso/blog/actions?query=workflow%3ALint)

Hugo で Markdown から静的サイトを生成し、GAE でホスティングするブログ

## Hugo サーバを立ち上げる

```sh
docker compose up
```

## デザインテーマ変更

例：hugo-notepadium

```sh
docker compose run --rm hugo \
  git submodule add https://github.com/cntrump/hugo-notepadium.git themes/hugo-notepadium
```

```toml
# config.toml
theme = "hugo-notepadium"
```

## 記事作成

```sh
docker compose run --rm hugo hugo new posts/my-first-post.md
```

or

```sh
docker compose run --rm hugo hugo new posts/my-first-post/index.md
```

### 公開・更新日時

- 公開日時：front matter の `date` を手で調整する
- 更新日時：git の最終コミット日時から自動で決まる（`config.toml` の `enableGitInfo`）。公開日と違う日なら「編集」の日付が記事に表示される

## OGP 画像生成

1. og-image.config.json に画像生成のための設定を追記

1. markdown の frontmatter に以下を記入
  
    ```yml
    images:
      - posts/<記事タイトル>/og-image.png
    ```

1. ローカルで画像生成を試す場合のコマンド

    ```sh
    docker build -t og-image og-image/
    docker run --rm \
      -v `pwd`:/go/src/github.com/Fukkatsuso/blog \
      -w /go/src/github.com/Fukkatsuso/blog \
      og-image og-image.config.json
    ```

## textlint をかける

必要なツールのインストール

```sh
npm install -g \
  textlint \
  textlint-rule-preset-ja-spacing \
  textlint-rule-preset-jtf-style
```

taichi.vscode-textlint（VSCode の拡張機能）をインストールして settings.json に以下を追記

```json
{
  "textlint.run": "onSave",
  "textlint.languages": [
      "markdown"
  ]
}
```

これにより、ファイル保存時に自動でチェックしてくれる。

## GitHub Actions の依存を固定する

workflow の `uses:` にはタグを書き、実際に使う commit SHA は `.github/workflows/actions.lock` で固定している。

`uses:` を追加、変更したら lockfile を更新してコミットする（Dependabot の PR では自動で更新される）。

```sh
gh extension install github/gh-actions-lock
gh actions-lock
```

## GAE へデプロイ

### Cloud Shell 上での準備

1. プロジェクト、GAE アプリの作成

    ```sh
    export PROJECT_ID=blog-XXXXXX
    gcloud projects create --name ${PROJECT_ID}
    gcloud config set project ${PROJECT_ID}
    gcloud app create
    ```

1. API を有効化（Cloud Build のために課金を有効にする）

    ```sh
    gcloud services enable appengine.googleapis.com

    gcloud alpha billing accounts list
    gcloud alpha billing projects link ${PROJECT_ID} --billing-account YYYYYY-ZZZZZZ-AAAAAA
    gcloud services enable cloudbilling.googleapis.com
    gcloud services enable cloudbuild.googleapis.com
    ```

1. サービスアカウントの作成

    ```sh
    export SA_NAME=githubactions
    gcloud iam service-accounts create ${SA_NAME} \
      --description="used by GitHub Actions" \
      --display-name="${SA_NAME}"
    gcloud iam service-accounts list

    export IAM_ACCOUNT=${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com
    ```

1. role 付与

    ```sh
    gcloud projects add-iam-policy-binding ${PROJECT_ID} \
      --member="serviceAccount:${IAM_ACCOUNT}" \
      --role='roles/compute.storageAdmin'
    gcloud projects add-iam-policy-binding ${PROJECT_ID} \
      --member="serviceAccount:${IAM_ACCOUNT}" \
      --role='roles/cloudbuild.builds.editor'
    gcloud projects add-iam-policy-binding ${PROJECT_ID} \
      --member="serviceAccount:${IAM_ACCOUNT}" \
      --role='roles/appengine.deployer'
    gcloud projects add-iam-policy-binding ${PROJECT_ID} \
      --member="serviceAccount:${IAM_ACCOUNT}" \
      --role='roles/appengine.appAdmin'
    gcloud projects add-iam-policy-binding ${PROJECT_ID} \
      --member="serviceAccount:${IAM_ACCOUNT}" \
      --role='roles/cloudbuild.builds.builder'
    gcloud iam service-accounts add-iam-policy-binding ${PROJECT_ID}@appspot.gserviceaccount.com \
      --member="serviceAccount:${IAM_ACCOUNT}" \
      --role='roles/iam.serviceAccountUser'
    ```

1. Workload Identity 連携の設定

    サービスアカウントキーを発行せず、GitHub Actions の OIDC トークンで認証する。
    このリポジトリの master ブランチで動く workflow だけを許可する。

    ```sh
    # gh api repos/Fukkatsuso/blog --jq .id
    export REPO_ID=286989161
    export PROJECT_NUMBER=$(gcloud projects describe ${PROJECT_ID} --format="value(projectNumber)")

    gcloud services enable iamcredentials.googleapis.com sts.googleapis.com \
      --project=${PROJECT_ID}

    gcloud iam workload-identity-pools create github \
      --project=${PROJECT_ID} \
      --location=global \
      --display-name="GitHub Actions"

    gcloud iam workload-identity-pools providers create-oidc blog \
      --project=${PROJECT_ID} \
      --location=global \
      --workload-identity-pool=github \
      --issuer-uri="https://token.actions.githubusercontent.com" \
      --attribute-mapping="google.subject=assertion.sub,attribute.repository_id=assertion.repository_id,attribute.ref=assertion.ref" \
      --attribute-condition="assertion.repository_id == '${REPO_ID}' && assertion.ref == 'refs/heads/master'"

    gcloud iam service-accounts add-iam-policy-binding ${IAM_ACCOUNT} \
      --project=${PROJECT_ID} \
      --role=roles/iam.workloadIdentityUser \
      --member="principalSet://iam.googleapis.com/projects/${PROJECT_NUMBER}/locations/global/workloadIdentityPools/github/attribute.repository_id/${REPO_ID}"
    ```

### GitHub の Secrets

- GCP_SA_EMAIL: サービスアカウントのメールアドレス（`${IAM_ACCOUNT}` の値）
- GCP_WORKLOAD_IDENTITY_PROVIDER: Workload Identity プロバイダのリソース名

    ```sh
    # Cloud Shell
    gcloud iam workload-identity-pools providers describe blog \
      --project=${PROJECT_ID} \
      --location=global \
      --workload-identity-pool=github \
      --format="value(name)"
    ```

### GitHub へ Push

- main.go と app.yaml を忘れずに
- 公開記事は `draft: false` にする
- master ブランチへの Push で自動的に GAE へデプロイしてくれる

### 古いビルドイメージの自動削除

デプロイのたびに Artifact Registry の `gae-standard` リポジトリへビルドイメージが溜まる。
デプロイ後は不要なので、最新 3 個だけを残して自動で削除する。

初回デプロイで `gae-standard` が作られた後に、一度だけ設定する。変更するときは `cleanup-policy.json` を編集して再実行する。

```sh
gcloud artifacts repositories set-cleanup-policies gae-standard \
  --project=${PROJECT_ID} \
  --location=asia-northeast1 \
  --policy=cleanup-policy.json \
  --no-dry-run
```

反映には 1 日ほどかかる。

## GitHub Pages へデプロイ（移行中）

GAE からの移行のため、master への Push で GAE と GitHub Pages の両方へデプロイしている（`.github/workflows/pages.yml`）。

- Settings > Pages の Source は「GitHub Actions」にする
- `baseURL` は Pages の設定から決まる。独自ドメインの設定を変えたら workflow を手動で再実行する

    ```sh
    gh workflow run pages.yml --ref master
    ```

## 参考

- [Hugo クイックスタート](https://gohugo.io/getting-started/quick-start/)
- デザインテーマ
  - [Hugo Notepadium](https://themes.gohugo.io/hugo-notepadium/)
- [gcloud リファレンス](https://cloud.google.com/sdk/gcloud/reference?hl=ja)
- [app.yaml リファレンス](https://cloud.google.com/appengine/docs/standard/go/config/appref?hl=ja)
- [markdownlint Rules](https://github.com/DavidAnson/markdownlint/blob/main/doc/Rules.md)
