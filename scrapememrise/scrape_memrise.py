"""
Скрипт для парсинга курса Memrise по анатомии человека.
Парсит названия костей на русском и английском, а также изображения карточек.
"""

import requests
from bs4 import BeautifulSoup
import json
import os
import re
from urllib.parse import urljoin, urlparse
from pathlib import Path
import time

# Selenium для рендеринга JavaScript (опционально)
try:
    from selenium import webdriver
    from selenium.webdriver.chrome.service import Service
    from selenium.webdriver.chrome.options import Options
    from selenium.webdriver.common.by import By
    from selenium.webdriver.support.ui import WebDriverWait
    from selenium.webdriver.support import expected_conditions as EC
    from webdriver_manager.chrome import ChromeDriverManager
    SELENIUM_AVAILABLE = True
except ImportError:
    SELENIUM_AVAILABLE = False
    print("Selenium не установлен. Установите: pip install selenium webdriver-manager")


class MemriseScraper:
    def __init__(self, course_url, output_dir="output", use_selenium=True):
        self.course_url = course_url
        self.output_dir = Path(output_dir)
        self.images_dir = self.output_dir / "images"
        self.use_selenium = use_selenium and SELENIUM_AVAILABLE
        self.session = requests.Session()
        self.session.headers.update({
            'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36'
        })
        
        # Создаем директории
        self.output_dir.mkdir(exist_ok=True)
        self.images_dir.mkdir(exist_ok=True)
        
        self.cards = []
        self.driver = None
        self.debug_mode = False  # Режим отладки (сохраняет HTML страниц)
        
        if self.use_selenium:
            self.init_selenium()
    
    def init_selenium(self):
        """Инициализировать Selenium WebDriver"""
        try:
            chrome_options = Options()
            chrome_options.add_argument('--headless')  # Запуск в фоновом режиме
            chrome_options.add_argument('--no-sandbox')
            chrome_options.add_argument('--disable-dev-shm-usage')
            chrome_options.add_argument('--disable-gpu')
            chrome_options.add_argument('--window-size=1920,1080')
            chrome_options.add_argument('user-agent=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36')
            
            service = Service(ChromeDriverManager().install())
            self.driver = webdriver.Chrome(service=service, options=chrome_options)
            self.driver.set_page_load_timeout(30)
            print("Selenium WebDriver инициализирован")
        except Exception as e:
            print(f"Ошибка инициализации Selenium: {e}")
            print("Продолжаем без Selenium...")
            self.use_selenium = False
            self.driver = None
    
    def fetch_page(self, url):
        """Получить HTML страницы (с поддержкой Selenium для JS)"""
        if self.use_selenium and self.driver:
            try:
                print(f"Загрузка страницы через Selenium: {url}")
                self.driver.get(url)
                # Ждем загрузки контента
                time.sleep(3)
                # Пробуем дождаться появления контента
                try:
                    WebDriverWait(self.driver, 10).until(
                        EC.presence_of_element_located((By.TAG_NAME, "body"))
                    )
                except:
                    pass
                return self.driver.page_source
            except Exception as e:
                print(f"Ошибка при загрузке через Selenium: {e}")
                # Fallback на requests
                pass
        
        # Обычный запрос через requests
        try:
            print(f"Загрузка страницы: {url}")
            response = self.session.get(url, timeout=10)
            response.raise_for_status()
            return response.text
        except requests.RequestException as e:
            print(f"Ошибка при загрузке страницы: {e}")
            return None
    
    def get_fullsize_image_url(self, img_url):
        """Получить URL полноразмерного изображения (убрать thumbor параметры)"""
        if not img_url:
            return None
        
        # Если URL содержит thumbor/unsafe/100x0/, убираем эту часть
        if 'thumbor/unsafe/100x0/' in img_url:
            # Заменяем thumbor/unsafe/100x0/ на пустую строку
            img_url = img_url.replace('thumbor/unsafe/100x0/', '')
        elif 'thumbor/unsafe/' in img_url:
            # Если есть другие thumbor параметры, пробуем извлечь оригинальный URL
            # Формат: https://static.memrise.com/thumbor/unsafe/100x0/uploads/things/images/...
            # Нужно: https://static.memrise.com/uploads/things/images/...
            match = re.search(r'/uploads/.*', img_url)
            if match:
                img_url = 'https://static.memrise.com' + match.group(0)
        
        return img_url
    
    def download_image(self, img_url, filename):
        """Скачать изображение (полноразмерное)"""
        try:
            # Получаем полноразмерный URL
            fullsize_url = self.get_fullsize_image_url(img_url)
            if not fullsize_url:
                return None
            
            # Если URL относительный, делаем его абсолютным
            if not fullsize_url.startswith('http'):
                fullsize_url = urljoin(self.course_url, fullsize_url)
            
            response = self.session.get(fullsize_url, timeout=10)
            response.raise_for_status()
            
            filepath = self.images_dir / filename
            with open(filepath, 'wb') as f:
                f.write(response.content)
            
            print(f"  Скачано изображение: {filename}")
            return str(filepath.relative_to(self.output_dir))
        except Exception as e:
            print(f"  Ошибка при скачивании изображения {img_url}: {e}")
            return None
    
    def parse_course_page(self, html):
        """Парсить главную страницу курса"""
        soup = BeautifulSoup(html, 'lxml')
        
        # Ищем ссылки на уровни/уроки курса
        # Memrise обычно использует структуру с уровнями
        level_links = []
        
        # Попробуем найти ссылки на уровни разными способами
        # Вариант 1: ссылки с классом level или lesson
        for link in soup.find_all('a', href=True):
            href = link.get('href', '')
            if '/level/' in href or '/lesson/' in href or '/thing/' in href:
                full_url = urljoin(self.course_url, href)
                if full_url not in level_links:
                    level_links.append(full_url)
        
        # Вариант 2: ищем в структуре данных курса
        # Memrise может использовать JSON данные в script тегах
        for script in soup.find_all('script'):
            if script.string and 'level' in script.string.lower():
                # Попробуем извлечь JSON данные
                try:
                    # Ищем JSON в тексте скрипта
                    json_match = re.search(r'\{.*\}', script.string, re.DOTALL)
                    if json_match:
                        data = json.loads(json_match.group())
                        # Обрабатываем данные если они содержат ссылки на уровни
                except:
                    pass
        
        return level_links
    
    def parse_level_page(self, html):
        """Парсить страницу уровня/урока с карточками"""
        soup = BeautifulSoup(html, 'lxml')
        cards = []
        
        # Memrise использует разные структуры для карточек
        # Ищем элементы карточек
        
        # Вариант 1: карточки в div с классом thing или card
        card_elements = soup.find_all(['div', 'li'], class_=re.compile(r'thing|card|word|item', re.I))
        
        for card_elem in card_elements:
            card_data = self.extract_card_data(card_elem)
            if card_data:
                cards.append(card_data)
        
        # Вариант 2: если карточки в таблице
        if not cards:
            tables = soup.find_all('table')
            for table in tables:
                rows = table.find_all('tr')
                for row in rows:
                    cells = row.find_all(['td', 'th'])
                    if len(cells) >= 2:
                        card_data = {
                            'russian': cells[0].get_text(strip=True),
                            'english': cells[1].get_text(strip=True),
                            'image': None
                        }
                        # Ищем изображение в строке
                        img = row.find('img')
                        if img and img.get('src'):
                            img_url = img.get('src')
                            img_filename = f"{len(cards)}_{card_data['russian'][:20]}.jpg"
                            img_filename = re.sub(r'[^\w\-_.]', '_', img_filename)
                            img_path = self.download_image(img_url, img_filename)
                            if img_path:
                                card_data['image'] = img_path
                        
                        if card_data['russian'] and card_data['english']:
                            cards.append(card_data)
        
        # Вариант 3: ищем в JSON данных на странице
        if not cards:
            for script in soup.find_all('script', type='application/json'):
                try:
                    data = json.loads(script.string)
                    cards.extend(self.extract_cards_from_json(data))
                except:
                    pass
        
        # Вариант 4: ищем все изображения и связанный текст
        if not cards:
            images = soup.find_all('img')
            for idx, img in enumerate(images):
                img_src = img.get('src') or img.get('data-src')
                if img_src and ('bone' in img_src.lower() or 'skeleton' in img_src.lower() or 'anatomy' in img_src.lower()):
                    # Ищем текст рядом с изображением
                    parent = img.find_parent()
                    if parent:
                        text_elements = parent.find_all(text=True, recursive=False)
                        text = ' '.join([t.strip() for t in text_elements if t.strip()])
                        
                        # Пробуем найти русский и английский текст
                        # Это зависит от структуры страницы
                        card_data = {
                            'russian': text[:50] if text else f"Кость {idx}",
                            'english': '',
                            'image': None
                        }
                        
                        img_filename = f"bone_{idx}.jpg"
                        img_path = self.download_image(img_src, img_filename)
                        if img_path:
                            card_data['image'] = img_path
                        
                        cards.append(card_data)
        
        return cards
    
    def extract_card_data(self, card_elem):
        """Извлечь данные карточки из элемента"""
        card_data = {
            'russian': '',
            'english': '',
            'image': None,
            'additional_info': ''  # Дополнительная информация (для мышц и т.д.)
        }
        
        # Ищем текст карточки
        text_elements = card_elem.find_all(text=True)
        texts = [t.strip() for t in text_elements if t.strip() and len(t.strip()) > 1]
        
        # Пробуем определить русский и английский текст
        # Обычно первый текст - русский, второй - английский
        if len(texts) >= 2:
            # Простая эвристика: если есть кириллица - это русский
            for text in texts:
                if any('\u0400' <= char <= '\u04FF' for char in text):
                    if not card_data['russian']:
                        card_data['russian'] = text
                elif text.isascii() and len(text) > 2:
                    if not card_data['english']:
                        card_data['english'] = text
        
        # Ищем изображение
        img = card_elem.find('img')
        if img:
            img_src = img.get('src') or img.get('data-src') or img.get('data-lazy-src')
            if img_src:
                # Создаем имя файла из русского названия
                safe_name = re.sub(r'[^\w\-_.]', '_', card_data['russian'][:30]) if card_data['russian'] else f"img_{len(self.cards)}"
                # Определяем расширение из URL или используем по умолчанию
                ext = 'png' if '.png' in img_src.lower() else 'jpg'
                img_filename = f"{safe_name}.{ext}"
                img_path = self.download_image(img_src, img_filename)
                if img_path:
                    card_data['image'] = img_path
        
        # Ищем дополнительную информацию (особенно для мышц)
        # Ищем в div с классами info, description, note, additional и т.д.
        info_elements = card_elem.find_all(['div', 'span', 'p'], class_=re.compile(r'info|description|note|additional|extra|detail', re.I))
        additional_texts = []
        for elem in info_elements:
            text = elem.get_text(strip=True)
            if text and len(text) > 3:
                additional_texts.append(text)
        
        if additional_texts:
            card_data['additional_info'] = ' | '.join(additional_texts)
        
        # Возвращаем карточку только если есть хотя бы один текст
        if card_data['russian'] or card_data['english']:
            return card_data
        return None
    
    def extract_cards_from_json(self, data, depth=0, max_depth=10):
        """Извлечь карточки из JSON данных (рекурсивно)"""
        if depth > max_depth:
            return []
        
        cards = []
        
        # Рекурсивно ищем структуры с данными карточек
        if isinstance(data, dict):
            # Ищем ключи, которые могут содержать карточки
            card_keys = ['things', 'words', 'items', 'cards', 'levels', 'data', 'results', 'content']
            for key in card_keys:
                if key in data:
                    items = data[key]
                    if isinstance(items, list):
                        for item in items:
                            if isinstance(item, dict):
                                card = self.parse_json_card(item)
                                if card:
                                    cards.append(card)
                    elif isinstance(items, dict):
                        # Если это словарь, пробуем найти в нем список
                        for sub_key, sub_value in items.items():
                            if isinstance(sub_value, list):
                                for item in sub_value:
                                    if isinstance(item, dict):
                                        card = self.parse_json_card(item)
                                        if card:
                                            cards.append(card)
            
            # Рекурсивно обрабатываем вложенные структуры
            for key, value in data.items():
                if isinstance(value, (dict, list)) and key not in card_keys:
                    cards.extend(self.extract_cards_from_json(value, depth + 1, max_depth))
        
        elif isinstance(data, list):
            for item in data:
                if isinstance(item, (dict, list)):
                    cards.extend(self.extract_cards_from_json(item, depth + 1, max_depth))
        
        return cards
    
    def parse_json_card(self, item):
        """Парсить карточку из JSON объекта"""
        if not isinstance(item, dict):
            return None
        
        card_data = {
            'russian': '',
            'english': '',
            'image': None,
            'additional_info': ''
        }
        
        # Ищем поля с текстом - более широкий поиск
        text_fields = ['text', 'word', 'name', 'title', 'label', 'value', 'content', 
                      'russian', 'ru', 'english', 'en', 'eng', 'translation', 'trans']
        
        for key, value in item.items():
            if not isinstance(value, str) or len(value.strip()) < 2:
                continue
            
            value = value.strip()
            
            # Проверяем, русский ли это текст
            if any('\u0400' <= char <= '\u04FF' for char in value):
                if not card_data['russian'] or key.lower() in ['russian', 'ru', 'text', 'word', 'name']:
                    card_data['russian'] = value
            elif value.isascii() and len(value) > 2:
                if not card_data['english'] or key.lower() in ['english', 'en', 'eng', 'translation']:
                    card_data['english'] = value
        
        # Ищем изображение - более широкий поиск
        image_keys = ['image', 'image_url', 'photo', 'picture', 'media', 'media_url', 
                     'img', 'thumbnail', 'thumb', 'url', 'src', 'image_src']
        
        for key in image_keys:
            if key in item:
                img_url = item[key]
                if isinstance(img_url, str) and img_url and ('http' in img_url or img_url.startswith('/')):
                    safe_name = re.sub(r'[^\w\-_.]', '_', card_data['russian'][:30]) if card_data['russian'] else f"img_{len(self.cards)}"
                    ext = 'png' if '.png' in img_url.lower() else 'jpg'
                    img_filename = f"{safe_name}_{len(self.cards)}.{ext}"
                    img_path = self.download_image(img_url, img_filename)
                    if img_path:
                        card_data['image'] = img_path
                    break
        
        # Ищем дополнительную информацию
        info_keys = ['additional_info', 'info', 'description', 'note', 'extra', 'detail', 
                    'hint', 'tip', 'comment', 'notes', 'details']
        
        for key in info_keys:
            if key in item:
                value = item[key]
                if isinstance(value, str) and value.strip():
                    card_data['additional_info'] = value.strip()
                    break
        
        # Если есть хотя бы русский или английский текст, возвращаем карточку
        if card_data['russian'] or card_data['english']:
            return card_data
        return None
    
    def get_course_id(self):
        """Извлечь course_id из URL курса"""
        # Из URL вида: https://community-courses.memrise.com/community/course/1553974/anatomiia-cheloveka/
        match = re.search(r'/course/(\d+)/', self.course_url)
        if match:
            return match.group(1)
        return None
    
    def try_api_endpoint(self, course_id, level_index):
        """Попробовать получить данные через API endpoint"""
        # Пробуем различные возможные API endpoints
        api_endpoints = [
            f"https://www.memrise.com/api/v1/course/{course_id}/level/{level_index}/",
            f"https://community-courses.memrise.com/api/v1/course/{course_id}/level/{level_index}/",
            f"https://www.memrise.com/api/v1/course/{course_id}/",
            f"https://community-courses.memrise.com/api/v1/course/{course_id}/",
        ]
        
        for endpoint in api_endpoints:
            try:
                print(f"  Пробуем API endpoint: {endpoint}")
                response = self.session.get(endpoint, timeout=10)
                if response.status_code == 200:
                    data = response.json()
                    cards = self.extract_cards_from_json(data)
                    if cards:
                        print(f"  Найдено карточек через API: {len(cards)}")
                        return cards
            except:
                pass
        
        return []
    
    def parse_preview_page(self, course_id, level_index):
        """Парсить preview страницу уровня"""
        # Сначала пробуем API
        api_cards = self.try_api_endpoint(course_id, level_index)
        if api_cards:
            return api_cards
        
        preview_url = f"https://community-courses.memrise.com/aprender/preview?course_id={course_id}&level_index={level_index}"
        html = self.fetch_page(preview_url)
        if not html:
            return []
        
        # Сохраняем HTML для отладки
        if self.debug_mode:
            debug_file = self.output_dir / f"debug_level_{level_index}.html"
            with open(debug_file, 'w', encoding='utf-8') as f:
                f.write(html)
            print(f"  HTML сохранен в: {debug_file}")
        
        cards = []
        soup = BeautifulSoup(html, 'lxml')
        
        # Ищем JSON данные в script тегах - более агрессивный поиск
        for script in soup.find_all('script'):
            if not script.string:
                continue
            
            script_text = script.string
            
            # Метод 1: Ищем window.__INITIAL_STATE__ или подобные
            patterns = [
                r'window\.__[A-Z_]+__\s*=\s*(\{.*?\});',
                r'window\.__[A-Z_]+__\s*=\s*(\[.*?\]);',
                r'var\s+[A-Z_]+\s*=\s*(\{.*?\});',
                r'const\s+[A-Z_]+\s*=\s*(\{.*?\});',
            ]
            
            for pattern in patterns:
                matches = re.finditer(pattern, script_text, re.DOTALL)
                for match in matches:
                    try:
                        data = json.loads(match.group(1))
                        extracted = self.extract_cards_from_json(data)
                        if extracted:
                            cards.extend(extracted)
                            print(f"  Найдено карточек в JSON (pattern): {len(extracted)}")
                    except:
                        pass
            
            # Метод 2: Ищем любые JSON объекты с ключами, связанными с карточками
            if 'thing' in script_text.lower() or 'card' in script_text.lower() or 'word' in script_text.lower():
                # Ищем большие JSON блоки
                json_blocks = re.findall(r'\{[^{}]*(?:\{[^{}]*\}[^{}]*)*\}', script_text, re.DOTALL)
                for block in json_blocks[:20]:  # Ограничиваем количество попыток
                    if len(block) > 100:  # Только достаточно большие блоки
                        try:
                            data = json.loads(block)
                            extracted = self.extract_cards_from_json(data)
                            if extracted:
                                cards.extend(extracted)
                        except:
                            pass
            
            # Метод 3: Пробуем найти API endpoints в JavaScript коде
            api_patterns = [
                r'["\']([^"\']*api[^"\']*things[^"\']*)["\']',
                r'["\']([^"\']*api[^"\']*levels[^"\']*)["\']',
                r'fetch\(["\']([^"\']+)["\']',
            ]
            
            for pattern in api_patterns:
                matches = re.findall(pattern, script_text)
                for api_url in matches:
                    if 'memrise.com' in api_url or api_url.startswith('/'):
                        full_url = api_url if api_url.startswith('http') else urljoin(self.course_url, api_url)
                        print(f"  Найден возможный API endpoint: {full_url}")
                        # Можно попробовать загрузить данные с этого endpoint
        
        # Также парсим HTML структуру
        html_cards = self.parse_level_page(html)
        if html_cards:
            cards.extend(html_cards)
            print(f"  Найдено карточек в HTML: {len(html_cards)}")
        
        return cards
    
    def scrape(self, max_levels=None):
        """Основной метод для парсинга курса"""
        print(f"Начинаем парсинг курса: {self.course_url}")
        
        course_id = self.get_course_id()
        if not course_id:
            print("Не удалось извлечь course_id из URL")
            return
        
        print(f"Course ID: {course_id}")
        
        # Пробуем парсить через preview страницы
        # Начинаем с level_index=0 и идем до тех пор, пока находим карточки
        level_index = 0
        max_attempts = max_levels or 50  # Максимум 50 уровней
        
        while level_index < max_attempts:
            print(f"\nПарсинг уровня {level_index}...")
            cards = self.parse_preview_page(course_id, level_index)
            
            if not cards:
                # Если не нашли карточки, пробуем еще несколько раз
                empty_count = 0
                for check_idx in range(level_index + 1, min(level_index + 3, max_attempts)):
                    check_cards = self.parse_preview_page(course_id, check_idx)
                    if check_cards:
                        level_index = check_idx
                        cards = check_cards
                        break
                    empty_count += 1
                
                if empty_count >= 2:
                    print(f"Не найдено карточек в уровнях {level_index}-{level_index+2}, завершаем парсинг")
                    break
            
            if cards:
                self.cards.extend(cards)
                print(f"  Найдено карточек: {len(cards)}")
                level_index += 1
                time.sleep(0.5)  # Небольшая задержка между запросами
            else:
                level_index += 1
        
        # Если через preview не получилось, пробуем обычный способ
        if not self.cards:
            print("\nПробуем альтернативный способ парсинга...")
            html = self.fetch_page(self.course_url)
            if html:
                level_links = self.parse_course_page(html)
                print(f"Найдено уровней/уроков: {len(level_links)}")
                
                if level_links:
                    for i, level_url in enumerate(level_links[:20]):
                        print(f"\nПарсинг уровня {i+1}/{len(level_links)}: {level_url}")
                        level_html = self.fetch_page(level_url)
                        if level_html:
                            cards = self.parse_level_page(level_html)
                            self.cards.extend(cards)
                            print(f"  Найдено карточек: {len(cards)}")
                        time.sleep(1)
                else:
                    cards = self.parse_level_page(html)
                    self.cards.extend(cards)
        
        # Сохраняем результаты
        self.save_results()
        
        print(f"\nПарсинг завершен! Найдено карточек: {len(self.cards)}")
    
    def __del__(self):
        """Закрыть Selenium driver при удалении объекта"""
        if self.driver:
            try:
                self.driver.quit()
            except:
                pass
    
    def save_results(self):
        """Сохранить результаты в JSON"""
        output_file = self.output_dir / "cards.json"
        
        with open(output_file, 'w', encoding='utf-8') as f:
            json.dump(self.cards, f, ensure_ascii=False, indent=2)
        
        print(f"\nРезультаты сохранены в: {output_file}")
        
        # Также создаем CSV файл для удобства
        csv_file = self.output_dir / "cards.csv"
        with open(csv_file, 'w', encoding='utf-8') as f:
            f.write("Russian,English,Image,AdditionalInfo\n")
            for card in self.cards:
                russian = card.get('russian', '').replace(',', ';').replace('\n', ' ')
                english = card.get('english', '').replace(',', ';').replace('\n', ' ')
                image = card.get('image', '')
                additional = card.get('additional_info', '').replace(',', ';').replace('\n', ' ')
                f.write(f"{russian},{english},{image},{additional}\n")
        
        print(f"CSV файл сохранен в: {csv_file}")


def main():
    course_url = "https://community-courses.memrise.com/community/course/1553974/anatomiia-cheloveka/"
    scraper = MemriseScraper(course_url, output_dir="output", use_selenium=True)
    scraper.debug_mode = True  # Включаем отладку для сохранения HTML
    scraper.scrape()


if __name__ == "__main__":
    main()

