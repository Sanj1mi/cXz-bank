# Git flow проекта cXz-Bank

## Ветки

| Ветка | Зачем | Откуда | Куда | Как мержить |
|---|---|---|---|---|
| `main` | стабильная версия | | | |
| `develop` | текущая разработка (default) | `main` | `main` | Create a merge commit |
| `feat/*`, `fix/*`, `chore/*`, `ci/*` | одна задача | `develop` | `develop` | Squash and merge |
| `hotfix/*` | срочный фикс | `main` | `main` | Squash and merge, затем PR `main → develop` (merge commit) |

В `main` и `develop` напрямую не пушим, только через PR с зелёным `checks`.

## Обычная задача

```bash
git switch develop && git pull
git switch -c feat/sign-up
# код
go build ./... && make test && make lint
git add -p                  # новые файлы: git add <путь>
git status                  # нет ли .env и мусора
git commit -m "feat(auth): add sign-up endpoint"
git push -u origin feat/sign-up
```

Дальше PR на GitHub: **проверить base = `develop`**, дождаться CI, просмотреть диф, Squash and merge, Delete branch.

```bash
git switch develop && git pull
git branch -D feat/sign-up  # только убедившись, что PR влит
git fetch --prune
```

## Релиз

PR `develop → main`, **Create a merge commit**, затем тег:

```bash
git switch main && git pull
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

## Коммиты

`тип(область): что сделано`. Типы: `feat`, `fix`, `refactor`, `test`, `docs`, `ci`, `chore`.

## Если что-то сломалось

**Сначала всегда:** `git status`, `git branch -vv`, `git log --oneline --graph --all -n 15`.

| Симптом | Причина и решение |
|---|---|
| `git branch` пустой, `yet to be born` | Нет ни одного коммита. Сделать первый. |
| `GH013: Repository rule violations` | Пуш в защищённую ветку. Перенести работу: `git switch -c feat/x`, запушить, открыть PR. |
| Закоммитил в `develop`, ещё не запушил | `git switch -c feat/x`, затем `git branch -f develop origin/develop`. |
| Незакоммиченные правки не в той ветке | `git switch -c feat/x` (правки переедут вместе с тобой). |
| PR влит не в ту ветку | Открыть PR из этой ветки в нужную. |
| Ветка отстала от `develop` | `git fetch && git merge origin/develop`, решить конфликты, `git push`. |
| Конфликт, хочу отменить | `git merge --abort` |
| Нужно откатить влитый коммит | `git revert <sha>` в новой ветке и PR. Для merge commit: `git revert -m 1 <sha>`. |
| Потерял коммит после `reset` | `git reflog`, затем `git switch -c rescue <sha>`. |
| Закоммитил секрет | **Сразу сменить секрет.** Потом чистить историю. |

## Если CI красный

1. Открыть Actions → запуск → `checks` → красный шаг. Или `gh run view --log-failed`.
2. Повторить шаг локально:

```bash
make lint
make test
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go run github.com/zricethezav/gitleaks/v8@latest git .
```

3. Чинить в той же ветке и пушить: PR обновится сам.

| Ошибка | Решение |
|---|---|
| `expected 'package', found 'EOF'` | Пустой `.go` файл. |
| `function main is undeclared` | В `package main` нет `func main()`. |
| `Go language version used to build golangci-lint is lower` | Обновить golangci-lint (локально и `version:` в `ci.yml`). |
| `govulncheck` нашёл уязвимость | Обновить модуль или версию Go, указанную в отчёте. |
| `gitleaks` нашёл секрет | Сменить секрет, убрать из кода и истории. |

Проверку `checks` не отключаем ради мержа. Если переименуешь job, обнови ruleset.
