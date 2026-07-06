import asyncio
import time
import aiohttp


URL_TABLE = {
    "instagram": {"url": "https://www.instagram.com"},
	"x_twitter": {"url": "https://www.x.com"},
	"linkedin":  {"url": "https://www.linkedin.com"},
}

async def ping_site(session: aiohttp.ClientSession, url_id: str, url: str):
    start_time = time.monotonic()
    try:
        async with session.get(url, timeout = 2) as response:
            if response.status == 200:
                end_time = time.monotonic()
                ping = (end_time - start_time)*1000
                return {"ping":ping, "status":"ONLINE", "url_id": url_id}
            else:
                return {"ping": 0, "status": "OFFLINE", "url_id": url_id}
    except:
            ping = 0 
            return {"ping":ping, "status":"OFFLINE", "url_id": url_id}

async def url_check_loop():
    async with aiohttp.ClientSession() as session:
        while True:
            
            tasks = []
            for url_id, data in URL_TABLE.items():

                task = ping_site(session, url_id, data["url"])
                tasks.append(task)
            
            results = await asyncio.gather(*tasks)
            
            for res in results:
                url_id = res["url_id"]
                URL_TABLE[url_id]["status"] = res["status"]
                URL_TABLE[url_id]["ping"] = res["ping"]
                
            for url_id, data in URL_TABLE.items():
                print(f"  {url_id}: {data['status']} | Ping: {data.get('ping')}ms")

            await asyncio.sleep(3)

if __name__ == "__main__":
    asyncio.run(url_check_loop())
            
        
    
    

            