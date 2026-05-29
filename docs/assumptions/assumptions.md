### What app does?

this application is for managing a cafe menu.

### Technical assumptions

1. shows all products with pagination and category filter.
2. there has to be an authentication system for admin to loggin.
3. admin can add, remove, modify a product (picture, title, price, description).
4. there has to be a suggestion and criticism section for clients to anonymously share their opinions with admins.
5. no login required for clients, everyone can see products by scaning menu QR-code or clicking on website link.

### Routs:

    clients:
    ":port/product"  GET products
    ":port/feedback" POST feedback

    admins:
    ":port/auth/loggin"   POST admin-loggin
    ":port/auth/register" POST admin-create-account (temporary enables)
    ":port/panel/menu"         GET panel features
    ":port/panel/product" GET products to modify
    ":port/panel/product/:productId"   DELETE product
    ":port/panel/product/:productId"   PATCH product details (picture, title, price, description)
    ":port/panel/product"   POST a new product
    ":port/panel/feedback"  GET client feedbacks
    ":port/panel/feedback/:feedbackId"  DELETE feeback by feedback-id
