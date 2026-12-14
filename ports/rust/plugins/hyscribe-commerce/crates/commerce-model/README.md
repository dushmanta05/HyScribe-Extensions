# commerce-model

WooCommerce's data objects, data stores and queries, for HyScribe Commerce.

## Objects crossing hooks

A WooCommerce object handed to a hook crosses as JSON (`Value::Json`), the bytes PHP would give another plugin that encodes it:

- Products, orders, customers and coupons: `wp_json_encode( $object->get_data() )`, which is `WC_Data::__toString()`. `get_data()` reads the saved props, not pending changes.
- The cart: `wp_json_encode( $cart )`, the public properties of `WC_Cart`.

`shapes::Shape::new( kind )` holds a new object's data in PHP's key order with each class's defaults; `set` changes a prop and `value` gives the hook argument. `shapes::Json` writes values as `wp_json_encode()` does with its default flags: `/` escaped, text past ASCII as UTF-16 escapes, floats as `serialize_precision` -1 prints them, a `WC_DateTime` as PHP encodes a `DateTime`. `reference/hooks/shapes.php` records the goldens in `tests/golden/`.
