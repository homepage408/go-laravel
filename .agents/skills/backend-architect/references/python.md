# Python

## Baseline

- Type hints everywhere public, checked by mypy or pyright. Ruff for lint and format. Lock dependencies (`uv`, Poetry, or pip-tools; follow the project).
- Pydantic at boundaries, dataclasses or plain classes in the domain.

## Async

- One blocking call in an `async def` stalls every request on that event loop. Use an async library, or `asyncio.to_thread`.
- In FastAPI, a plain `def` endpoint runs in a thread pool. That is the right choice for blocking libraries.
- Bound fan-out with a semaphore. `TaskGroup` cancels siblings on failure; bare `gather` does not.
- Keep a reference to tasks from `create_task`, or they may be garbage collected.
- CPU-bound work goes to processes or a worker, because the GIL limits threads in the standard build.

## SQLAlchemy

- One session per request or unit of work. Sessions are not safe to share between concurrent tasks.
- Lazy loading causes N+1 queries, and raises under async. Use `selectinload` or `joinedload` explicitly.
- `expire_on_commit=False` is usually wanted with async sessions.

## Services

- Load settings once, validate at startup, and fail fast.
- Background tasks inside the web process die with it. Use a queue such as Celery, RQ, or Arq when the work must happen.
- Worker count multiplies the database pool. Check the total against the server's connection limit.
- Set timeouts explicitly: `requests` has none by default.

## Pitfalls

Mutable default arguments; naive datetimes (use timezone-aware UTC); `except Exception: pass`; floats for money (use `Decimal`); unpickling untrusted data.
