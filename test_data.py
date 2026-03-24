import pymongo

client = pymongo.MongoClient("mongodb://192.168.31.44:27017")
db = client["albion_collector"]
collection = db["player_battle_indexes"]

player = "oyay"
battles = list(collection.find({"players": player.lower()}))
print(len(battles))
