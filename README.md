# MapUp Interview — API Documentation

## 📌 Overview

This allows you to:

* Add locations
* Retrieve locations by category
* Retrieve nearby locations
* Calculate trip costs with tolls

All requests are served on `https://api-mapup.onrender.com`.

---

## 📍 Add a Location

### `POST /locations`

Use the following cURL commands to add various locations.

#### Example 1: Bayview Diner

```bash
curl -X POST https://api-mapup.onrender.com/locations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Devprayag cafe",
    "address": "Devprayag",
    "latitude": 30.146110518509747,
    "longitude": 78.59853034869136,
    "category": "restaurant"
  }'
```

#### Example 2: Jolly Grant Airport

```bash
curl -X POST http://localhost:8080/locations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Airport",
    "address": "Jolly Grant Airport, Dehradun",
    "latitude": 30.201552623922193,
    "longitude": 78.20574627189214,
    "category": "restaurant"
  }'
```

```bash
curl -X POST http://localhost:8080/locations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Isha Foundation Bhojanalaya",
    "address": "Isha Foundation",
    "latitude": 10.963030357823524,
    "longitude": 76.74245762083767,
    "category": "restaurant"
  }'
```

#### Example 3: Somers Point

```bash
curl -X POST http://localhost:8080/locations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Somers Point",
    "address": "789 Some Street",
    "latitude": 39.3230070016561,
    "longitude": -74.6161949840383,
    "category": "restaurant"
  }'
```

#### Example 4: Ocean Breeze Cafe

```bash
curl -X POST http://localhost:8080/locations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Ocean Breeze Cafe",
    "address": "456 Ocean Ave",
    "latitude": 39.322,
    "longitude": -74.617,
    "category": "restaurant"
  }'
```

#### Example 5: Dockside Eats

```bash
curl -X POST http://localhost:8080/locations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Dockside Eats",
    "address": "111 Marina Blvd",
    "latitude": 39.3231,
    "longitude": -74.6160,
    "category": "restaurant"
  }'
```

Example Response:

```json
{
  "id": 1,
  "time_ns": 13703231177
}
```

---

## 📥 Get All Locations by Category

### `GET /locations/{category}`

Example:

```bash
curl -X GET https://api-mapup.onrender.com/locations/restaurant \
  -H "Content-Type: application/json"
```

---

## 🔍 Search Nearby Locations

### `POST /search`

```bash
curl -X POST https://api-mapup.onrender.com/search \
  -H "Content-Type: application/json" \
  -d '{
    "latitude": 39.321784,
    "longitude": -74.617562,
    "category": "restaurant",
    "radius_km": 2
  }'
```

---

## 🚗 Calculate Trip Cost

### `POST /trip-cost/{location_id}`

Requires API Key via `x-api-key` header.

#### Example 1:

```bash
curl -X POST http://localhost:8080/trip-cost/11 \
  -H "Content-Type: application/json" \
  -H "x-api-key: fGfqTbHD4d2jDHtfhDJGrr74mtNrgTn7" \
  -d '{
    "latitude": 30.294561488208572,
    "longitude": 77.99673983612657
  }'
```

#### Example 2:

```bash
curl -X POST https://api-mapup.onrender.com/trip-cost/11 \
  -H "Content-Type: application/json" \
  -H "x-api-key: fGfqTbHD4d2jDHtfhDJGrr74mtNrgTn7" \
  -d '{
    "latitude": 28.38207010031727,
    "longitude": 77.43327011338474
  }'
```

