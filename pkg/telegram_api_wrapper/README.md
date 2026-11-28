# Telegram Bot API client

This wrapper implements [`getMe`, `sendMessage`, and `getUpdates`](https://core.telegram.org/bots/api)
over HTTPS. Run `task telegram:generate` from the repository root to generate
the protobuf messages, Kratos HTTP client, and GoWrap observability wrappers.

```go
client, err := telegram_api_wrapper.NewClient(ctx, botToken)
if err != nil {
    return err
}
me, err := client.GetMe(ctx, &emptypb.Empty{})
```

Pass `WithTracerOption(tracer)` and `WithMetricsOption(registry)` to enable
the shared wrappers. Keep the bot token in a secret store or an environment
variable, not in source code. Use `structpb.NewNumberValue` for a numeric
`SendMessageRequest.ChatId`, or `structpb.NewStringValue` for a channel username.

`GetUpdates` uses polling, which cannot be used while a webhook is active.
To acknowledge processed updates, pass their highest `update_id` plus one as
the next offset. Use a polling timeout of up to 60 seconds with this client.
Telegram API failures return an `*APIError` containing the upstream error code
and response parameters, including `retry_after` when provided.
