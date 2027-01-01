# ADR-0002: Additive Q4 2026 contract migration

- Дата: 2027-01-01
- Статус: принято, Unreleased

## Контекст

У соседних market routes различается auth: публичные quotes/schedules не требуют ключей, новые charts требуют signed read-only. Current OI history принимает interval, тогда как legacy helper отправляет limit/time range. Смена всех routes, map number types или write-body policy сломала бы существующие соглашения.

## Решение и альтернативы

Не применять blanket unsigned market prefix и не подменять legacy endpoint. Использовать узкий проверенный GET allowlist с тремя timestamp exceptions, сохраняя signed policy для неизвестных routes. Добавить отдельные current-contract helpers и raw access для precision. Сохранить публичные сигнатуры и значения legacy constants; исправить только wire aliases, подтверждённые документацией. Новый Signal POST следует query contract; legacy writes не переписываются глобально.

## Последствия

Новые helper имена отличают несовместимые pagination/shape contracts. Legacy метод сам по себе не доказывает актуальную серверную поддержку. Context/number ограничения старых map helpers остаются явными; raw evidence не доказывает completeness/finality. SDK не повторяет writes. Ошибочные loops/cooldowns принадлежат приложению. Источники, 87-entry registry и offline tests описаны в `../API_AUDIT_2026_Q4.md`.
