import httpx
from openhost_test_harness import OpenhostStack
from playwright.sync_api import Page
from playwright.sync_api import expect


def test_health_endpoint(stack: OpenhostStack) -> None:
    response = httpx.get(f"{stack.app_url}/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_state_before_login(stack: OpenhostStack) -> None:
    state = stack.owner_session.get(f"{stack.url}/api/state").json()
    assert state["account"] == {"logged_in": False, "state": "LOGGED_OUT"}
    assert {f["id"] for f in state["login_flows"]} == {"instagram", "instagram-password"}
    assert state["login_step"] is None


def test_cookie_login_step_renders(stack: OpenhostStack, page: Page) -> None:
    stack.playwright_login(page)
    page.goto(stack.url)
    expect(page.get_by_role("heading", name="Log in to Instagram")).to_be_visible()
    page.get_by_role("button", name="Cookies from instagram.com").click()
    expect(page.get_by_role("heading", name="Log in with instagram.com cookies")).to_be_visible()
    expect(page.get_by_label("cURL command or cookies")).to_be_visible()
    page.get_by_role("button", name="Cancel").click()
    expect(page.get_by_role("heading", name="Log in to Instagram")).to_be_visible()


def test_incomplete_cookies_are_rejected(stack: OpenhostStack) -> None:
    session = stack.owner_session
    step = session.post(f"{stack.url}/api/login/start", json={"flow_id": "instagram"}).json()
    assert step["type"] == "cookies"
    response = session.post(f"{stack.url}/api/login/submit", json={"fields": {"raw": "csrftoken=x"}})
    # Checked before anything is sent to Instagram.
    assert response.status_code == 400
    assert "sessionid" in response.json()["detail"]
    session.post(f"{stack.url}/api/login/cancel")


MESSAGING = "github.com/cloud-in-a-bottle/messaging-service-spec"


def test_messaging_service_through_the_router(stack: OpenhostStack) -> None:
    consumer = stack.deploy_service_consumer(MESSAGING, shortname="messaging", grants=["read", "write"])
    denied = consumer.call("v1/account", method="GET")
    assert denied.status == 403
    assert denied.body["error"] == "permission_required"
    assert {k: denied.body["required_grant"][k] for k in ("grant", "scope")} == {"grant": "read", "scope": "global"}

    stack.grant(consumer.app_id, MESSAGING, "read")
    account = consumer.call("v1/account", method="GET")
    assert account.status == 200, account.body
    assert account.body["network"] == "instagram"
    assert account.body["state"] == "logged_out"
    chats = consumer.call("v1/chats", method="GET")
    assert chats.status == 200, chats.body
    assert chats.body == {"chats": [], "next_cursor": None}

    write = consumer.call("v1/chats", payload={"address": "instagram:1"})
    assert write.status == 403
    assert {k: write.body["required_grant"][k] for k in ("grant", "scope")} == {"grant": "write", "scope": "global"}
    stack.grant(consumer.app_id, MESSAGING, "write")
    write = consumer.call("v1/chats", payload={"address": "instagram:1"})
    assert write.status == 503
    assert write.body["error"] == "not_connected"
