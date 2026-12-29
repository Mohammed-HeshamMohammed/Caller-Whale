"""Runs the billing service.

  python -m callerwhale_billing          serve (applies database setup first)
  python -m callerwhale_billing health   the container's health check
  python -m callerwhale_billing stripe-prices   makes the plans' products and prices at Stripe (run by hand, after a plan's price changes)
"""

import logging
import os
import sys
import urllib.request

from . import config, db
from .app import create_app
from .store import Store
from .stripe_provider import Stripe


def health() -> int:
    port = os.environ.get("PORT", "8103")
    try:
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/healthz", timeout=3) as res:
            return 0 if res.status == 200 else 1
    except OSError:
        return 1


def main() -> int:
    if sys.argv[1:] == ["health"]:
        return health()
    logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
    settings = config.load(dict(os.environ))
    if not settings.paddle_webhook_secret:
        logging.warning("PADDLE_WEBHOOK_SECRET is not set: every payment webhook will be refused")
    if not settings.tokens:
        logging.warning("no BILLING_TOKEN_<CALLER> is set: no service can reserve minutes or credits")
    pool = db.open_pool(settings.database_url)
    for name in db.apply_setup(pool):
        logging.info("applied database setup %s", name)
    if sys.argv[1:] == ["stripe-prices"]:
        if not settings.stripe_secret_key:
            print("Set STRIPE_SECRET_KEY, STRIPE_WEBHOOK_SECRET and STRIPE_RETURN_URL first.")
            return 1
        made = Stripe(settings.stripe_secret_key, settings.stripe_return_url).make_prices(Store(pool, settings.stripe_test))
        print("\n".join(made) or "Every plan is already on sale at its price.")
        return 0
    if settings.stripe_secret_key.startswith("sk_"):
        logging.warning("STRIPE_SECRET_KEY is a full-access key: use one limited to what billing does (rk_, see the README)")
    if settings.stripe_test:
        logging.warning("STRIPE_SECRET_KEY is a test key: plans can be bought with test cards, and no money moves")
    import uvicorn

    uvicorn.run(create_app(settings, Store(pool, settings.stripe_test)), host="0.0.0.0", port=settings.port, access_log=False, proxy_headers=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
