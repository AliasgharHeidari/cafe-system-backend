curl -X POST "http://localhost:4000/panel/product" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhZG1pbl9pZCI6MSwiZXhwIjoxNzc5ODQwNDYxfQ.NXo0XKGaD6uQu-0WbwqsmZoe_IE3QsbYnFTuAgFRxdw" \
  -H "Content-Type: application/json" \
     -d '{"title":"red mohito", "price":130000, "description":"A very pleasant drink", "imageLink":"https://parsiday.com/wp-content/uploads/2022/07/Red-mojito.jpg" }'
echo ""
