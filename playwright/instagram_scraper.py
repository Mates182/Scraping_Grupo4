# instagram_scraper_api.py
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from typing import List, Dict
from playwright.sync_api import sync_playwright
import time, random, os, json
from dotenv import load_dotenv

# Cargar variables de entorno
load_dotenv()

# ----------------------------
# MODELO DE PETICIÓN
# ----------------------------
class ScrapeRequest(BaseModel):
    username: str
    max_followers: int = 50

# ----------------------------
# APP
# ----------------------------
app = FastAPI(title="Instagram Scraper API")

# ----------------------------
# SCRAPER
# ----------------------------
class InstagramScraper:
    def __init__(self):
        self.browser = None
        self.context = None
        self.page = None
        self.playwright = None
        self.followers_data = []

    def initialize(self, headless=True):
        self.playwright = sync_playwright().start()
        self.browser = self.playwright.chromium.launch(
            headless=headless,
            slow_mo=500,
            args=['--disable-blink-features=AutomationControlled']
        )
        self.context = self.browser.new_context(
            viewport={'width': 390, 'height': 844},
            user_agent='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36',
            locale='es-ES'
        )
        self.context.add_init_script("Object.defineProperty(navigator, 'webdriver', {get: () => undefined});")
        self.page = self.context.new_page()

    def login_with_sessionid(self, sessionid):
        self.page.goto("https://www.instagram.com/")
        time.sleep(5)
        self.context.add_cookies([{
            'name': 'sessionid',
            'value': sessionid,
            'domain': '.instagram.com',
            'path': '/'
        }])
        self.page.reload()
        time.sleep(5)
        return "accounts/login" not in self.page.url

    def navigate_to_profile(self, username):
        profile_url = f"https://www.instagram.com/{username}/"
        self.page.goto(profile_url)
        time.sleep(2)
        if "Esta página no está disponible" in self.page.content():
            raise Exception(f"Perfil {username} no encontrado")

    def open_followers_dialog(self):
        followers_link = self.page.locator('a[href*="/followers/"]').first
        if followers_link:
            followers_link.click()
            time.sleep(3)
            return True
        return False

    def extract_followers(self, max_count=50):
        followers = []
        last_count = 0
        max_scroll_attempts = 30

        self.page.wait_for_selector('div[role="dialog"]', timeout=10000)
        scroll_selector = (
            "body > div.x1n2onr6.xzkaem6 > div:nth-child(2) > div > div "
            "> div.x9f619.x1n2onr6.x1ja2u2z > div > div.x1uvtmcs.x4k7w5x."
            "x1h91t0o.x1beo9mf.xaigb6o.x12ejxvf.x3igimt.xarpa2k.xedcshv."
            "x1lytzrv.x1t2pt76.x7ja8zs.x1n2onr6.x1qrby5j.x1jfb8zj > div > div "
            "> div > div > div.x7r02ix.x15fl9t6.x1yw9sn2.x1evh3fb.x4giqqa."
            "xb88tzc.xw2csxc.x1odjw0f.x5fp0pe > div > div > div.x6nl9eh."
            "x1a5l9x9.x7vuprf.x1mg3h75.x1lliihq.x1iyjqo2.xs83m0k.xz65tgg."
            "x1rife3k.x1n2onr6"
        )
        scroll_container = self.page.locator(scroll_selector)
        self.page.wait_for_selector(scroll_selector, timeout=10000)

        for _ in range(max_scroll_attempts):
            follower_elements = self.page.locator('div[role="dialog"] a[href^="/"][role="link"]').all()
            for el in follower_elements:
                href = el.get_attribute("href")
                if href and href.startswith("/") and href != "/":
                    username = href.strip("/").split("/")[0]
                    if username not in [f['username'] for f in followers]:
                        followers.append({"username": username})
                        if len(followers) >= max_count:
                            self.followers_data = followers
                            return followers
            if len(follower_elements) == last_count:
                break
            last_count = len(follower_elements)
            scroll_container.evaluate("el => el.scrollTop = el.scrollHeight")
            time.sleep(random.uniform(1.5, 2.5))

        self.followers_data = followers
        return followers

    def close(self):
        if self.browser: self.browser.close()
        if self.playwright: self.playwright.stop()

# ----------------------------
# ENDPOINT
# ----------------------------
@app.post("/followers", response_model=List[Dict[str, str]])
def scrape_followers(request: ScrapeRequest):
    scraper = InstagramScraper()
    scraper.initialize(headless=True)

    sessionid = os.getenv('INSTAGRAM_SESSIONID')
    if not sessionid:
        raise HTTPException(status_code=400, detail="No sessionid en variables de entorno")
    if not scraper.login_with_sessionid(sessionid):
        scraper.close()
        raise HTTPException(status_code=401, detail="Login fallido con sessionid")

    try:
        scraper.navigate_to_profile(request.username)
        if not scraper.open_followers_dialog():
            scraper.close()
            raise HTTPException(status_code=404, detail="No se pudo abrir la lista de seguidores")
        followers = scraper.extract_followers(request.max_followers)
        return followers
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
    finally:
        scraper.close()
        
        
