// SPDX-License-Identifier: AGPL-3.0-or-later

//! The post types and taxonomies of `WC_Post_Types::register_post_types()`
//! and `register_taxonomies()`, with WooCommerce's arguments.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, content, i18n::translate, query};
use serde_json::{Value as Json, json};

use super::options;

/// What the registrations read of the site.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Settings {
    /// `wc_get_permalink_structure()`'s `product_rewrite_slug`, none when empty.
    pub product_slug: String,
    /// Its `category_rewrite_slug`.
    pub category_slug: String,
    /// Its `tag_rewrite_slug`.
    pub tag_slug: String,
    /// Its `attribute_rewrite_slug`.
    pub attribute_slug: String,
    /// `woocommerce_enable_reviews` is `yes`.
    pub reviews: bool,
    /// The shop page's path, none without a shop page.
    pub shop_path: Option<String>,
    /// The theme supports WooCommerce or is a block theme.
    pub theme_support: bool,
}

impl Default for Settings {
    /// A new install's.
    fn default() -> Settings {
        Settings {
            product_slug: "product".into(),
            category_slug: "product-category".into(),
            tag_slug: "product-tag".into(),
            attribute_slug: String::new(),
            reviews: true,
            shop_path: Some("shop".into()),
            theme_support: true,
        }
    }
}

/// A global attribute, a row of `woocommerce_attribute_taxonomies`.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Attribute {
    /// `attribute_name`, the slug without `pa_`.
    pub name: String,
    /// `attribute_label`, empty to show the name.
    pub label: String,
    /// `attribute_public`.
    pub public: bool,
}

impl Settings {
    /// The site's options: the permalinks, the reviews, the shop page and
    /// what the theme was last known to support.
    pub fn read() -> Result<Settings, SdkError> {
        let standard = Settings::default();
        let mut read = options::values(&[
            "woocommerce_permalinks",
            "woocommerce_shop_page_id",
            "woocommerce_enable_reviews",
            "current_theme_supports_woocommerce",
        ])?
        .into_iter();
        let saved: Json = match read.next().flatten() {
            Some(Value::Json(json)) => serde_json::from_str(&json).unwrap_or(Json::Null),
            _ => Json::Null,
        };
        let mut text = || {
            read.next()
                .flatten()
                .as_ref()
                .and_then(options::scalar)
                .unwrap_or_default()
        };
        let shop = text().parse::<u64>().unwrap_or(0);
        let reviews = text() != "no";
        let theme_support = text() == "yes";
        let slug = |key: &str, fallback: &str| -> String {
            let base = match saved.get(key).and_then(Json::as_str) {
                Some(base) if !base.is_empty() => base,
                _ => fallback,
            };
            base.trim_end_matches('/').into()
        };
        // `init` cannot read posts yet, so there the shop page's path is unknown.
        let shop_path = match query::get_post(shop) {
            Ok(Some(post)) if shop > 0 => Some(post.name),
            _ => None,
        };
        Ok(Settings {
            product_slug: slug("product_base", &standard.product_slug),
            category_slug: slug("category_base", &standard.category_slug),
            tag_slug: slug("tag_base", &standard.tag_slug),
            attribute_slug: slug("attribute_base", &standard.attribute_slug),
            reviews,
            shop_path,
            theme_support,
        })
    }
}

fn caps() -> Json {
    json!({
        "manage_terms": "manage_product_terms",
        "edit_terms": "edit_product_terms",
        "delete_terms": "delete_product_terms",
        "assign_terms": "assign_product_terms",
    })
}

/// `register_post_type( 'product', ... )`'s arguments.
pub fn product(settings: &Settings) -> Json {
    let mut supports = json!([
        "title",
        "editor",
        "excerpt",
        "thumbnail",
        "custom-fields",
        "publicize",
        "wpcom-markdown"
    ]);
    if let (true, Some(list)) = (settings.reviews, supports.as_array_mut()) {
        list.push("comments".into());
    }
    let has_archive = match (&settings.shop_path, settings.theme_support) {
        (Some(path), true) => json!(path),
        (None, true) => json!("shop"),
        _ => json!(false),
    };
    let rewrite = if settings.product_slug.is_empty() {
        json!(false)
    } else {
        json!({"slug": settings.product_slug, "with_front": false, "feeds": true})
    };
    json!({
        "labels": {
            "name": translate("Products"),
            "singular_name": translate("Product"),
            "all_items": translate("All Products"),
            "menu_name": translate("Products"),
            "add_new": translate("Add New"),
            "add_new_item": translate("Add new product"),
            "edit": translate("Edit"),
            "edit_item": translate("Edit product"),
            "new_item": translate("New product"),
            "view_item": translate("View product"),
            "view_items": translate("View products"),
            "search_items": translate("Search products"),
            "not_found": translate("No products found"),
            "not_found_in_trash": translate("No products found in trash"),
            "parent": translate("Parent product"),
            "featured_image": translate("Product image"),
            "set_featured_image": translate("Set product image"),
            "remove_featured_image": translate("Remove product image"),
            "use_featured_image": translate("Use as product image"),
            "insert_into_item": translate("Insert into product"),
            "uploaded_to_this_item": translate("Uploaded to this product"),
            "filter_items_list": translate("Filter products"),
            "items_list_navigation": translate("Products navigation"),
            "items_list": translate("Products list"),
            "item_link": translate("Product Link"),
            "item_link_description": translate("A link to a product."),
        },
        "description": translate("This is where you can browse products in this store."),
        "public": true,
        "show_ui": true,
        "menu_icon": "dashicons-archive",
        "capability_type": "product",
        "map_meta_cap": true,
        "publicly_queryable": true,
        "exclude_from_search": false,
        "hierarchical": false,
        "rewrite": rewrite,
        "query_var": true,
        "supports": supports,
        "has_archive": has_archive,
        "show_in_nav_menus": true,
        "show_in_rest": true,
    })
}

/// `register_post_type( 'product_variation', ... )`'s arguments.
pub fn variation() -> Json {
    json!({
        "label": translate("Variations"),
        "public": false,
        "hierarchical": false,
        "supports": false,
        "capability_type": "product",
        "rewrite": false,
    })
}

/// A taxonomy to register: its name, the post types and the arguments.
pub type Taxonomy = (String, Vec<String>, Json);

fn hidden(label: &str, objects: &[&str], name: &str, query_var: bool) -> Taxonomy {
    (
        name.into(),
        objects.iter().map(|o| (*o).into()).collect(),
        json!({
            "hierarchical": false,
            "show_ui": false,
            "show_in_nav_menus": false,
            "query_var": query_var,
            "rewrite": false,
            "public": false,
            "label": translate(label),
        }),
    )
}

/// The product taxonomies but the attributes, as a front end request
/// registers them.
pub fn taxonomies(settings: &Settings) -> Vec<Taxonomy> {
    let both = ["product", "product_variation"];
    alloc::vec![
        hidden("Product type", &["product"], "product_type", false),
        hidden("Product visibility", &both, "product_visibility", false),
        category(settings),
        tag(settings),
        shipping_class(&both),
        hidden(
            "POS Product visibility",
            &both,
            "pos_product_visibility",
            false
        ),
    ]
}

fn category(settings: &Settings) -> Taxonomy {
    (
        "product_cat".into(),
        alloc::vec!["product".into()],
        json!({
            "hierarchical": true,
            "update_count_callback": "_wc_term_recount",
            "label": translate("Categories"),
            "labels": {
                "name": translate("Product categories"),
                "singular_name": translate("Category"),
                "menu_name": translate("Categories"),
                "search_items": translate("Search categories"),
                "all_items": translate("All categories"),
                "parent_item": translate("Parent category"),
                "parent_item_colon": translate("Parent category:"),
                "edit_item": translate("Edit category"),
                "update_item": translate("Update category"),
                "add_new_item": translate("Add new category"),
                "new_item_name": translate("New category name"),
                "not_found": translate("No categories found"),
                "item_link": translate("Product Category Link"),
                "item_link_description": translate("A link to a product category."),
                "template_name": translate("Products by Category"),
            },
            "show_in_rest": true,
            "show_ui": true,
            "query_var": true,
            "capabilities": caps(),
            "rewrite": {"slug": settings.category_slug, "with_front": false, "hierarchical": true},
        }),
    )
}

fn tag(settings: &Settings) -> Taxonomy {
    (
        "product_tag".into(),
        alloc::vec!["product".into()],
        json!({
            "hierarchical": false,
            "update_count_callback": "_wc_term_recount",
            "label": translate("Product tags"),
            "labels": {
                "name": translate("Product tags"),
                "singular_name": translate("Tag"),
                "menu_name": translate("Tags"),
                "search_items": translate("Search tags"),
                "all_items": translate("All tags"),
                "edit_item": translate("Edit tag"),
                "update_item": translate("Update tag"),
                "add_new_item": translate("Add new tag"),
                "new_item_name": translate("New tag name"),
                "popular_items": translate("Popular tags"),
                "separate_items_with_commas": translate("Separate tags with commas"),
                "add_or_remove_items": translate("Add or remove tags"),
                "choose_from_most_used": translate("Choose from the most used tags"),
                "not_found": translate("No tags found"),
                "item_link": translate("Product Tag Link"),
                "item_link_description": translate("A link to a product tag."),
                "template_name": translate("Products by Tag"),
            },
            "show_in_rest": true,
            "show_ui": true,
            "query_var": true,
            "capabilities": caps(),
            "rewrite": {"slug": settings.tag_slug, "with_front": false},
        }),
    )
}

fn shipping_class(objects: &[&str]) -> Taxonomy {
    (
        "product_shipping_class".into(),
        objects.iter().map(|o| (*o).into()).collect(),
        json!({
            "hierarchical": false,
            "update_count_callback": "_update_post_term_count",
            "label": translate("Shipping classes"),
            "labels": {
                "name": translate("Product shipping classes"),
                "singular_name": translate("Shipping class"),
                "menu_name": translate("Shipping classes"),
                "search_items": translate("Search shipping classes"),
                "all_items": translate("All shipping classes"),
                "parent_item": translate("Parent shipping class"),
                "parent_item_colon": translate("Parent shipping class:"),
                "edit_item": translate("Edit shipping class"),
                "update_item": translate("Update shipping class"),
                "add_new_item": translate("Add new shipping class"),
                "new_item_name": translate("New shipping class Name"),
            },
            "public": false,
            "show_ui": false,
            "show_in_quick_edit": false,
            "show_in_nav_menus": false,
            "query_var": false,
            "capabilities": caps(),
            "rewrite": false,
        }),
    )
}

/// The taxonomy of a global attribute, `pa_<name>`.
pub fn attribute(settings: &Settings, attribute: &Attribute) -> Taxonomy {
    let label = if attribute.label.is_empty() {
        &attribute.name
    } else {
        &attribute.label
    };
    let on = |text: &str| translate(text).replace("%s", label);
    let rewrite = if attribute.public && !attribute.name.is_empty() {
        json!({
            "slug": alloc::format!("{}/{}", settings.attribute_slug, attribute.name),
            "with_front": false,
            "hierarchical": true,
        })
    } else {
        json!(false)
    };
    (
        alloc::format!("pa_{}", attribute.name),
        alloc::vec!["product".into()],
        json!({
            "hierarchical": false,
            "update_count_callback": "_update_post_term_count",
            "labels": {
                "name": on("Product %s"),
                "singular_name": label,
                "search_items": on("Search %s"),
                "all_items": on("All %s"),
                "parent_item": on("Parent %s"),
                "parent_item_colon": on("Parent %s:"),
                "edit_item": on("Edit %s"),
                "update_item": on("Update %s"),
                "add_new_item": on("Add new %s"),
                "new_item_name": on("New %s"),
                "not_found": on("No &quot;%s&quot; found"),
                "back_to_items": on("&larr; Back to \"%s\" attributes"),
            },
            "show_ui": true,
            "show_in_quick_edit": false,
            "show_in_menu": false,
            "meta_box_cb": false,
            "query_var": attribute.public,
            "rewrite": rewrite,
            "sort": false,
            "public": attribute.public,
            "show_in_nav_menus": false,
            "capabilities": caps(),
        }),
    )
}

/// Registers the taxonomies and the post types, in `init`, in the order
/// WooCommerce does.
pub fn register(settings: &Settings, attributes: &[Attribute]) -> Result<(), SdkError> {
    let attributes = attributes.iter().map(|one| attribute(settings, one));
    for (name, objects, args) in taxonomies(settings).into_iter().chain(attributes) {
        content::register_taxonomy(&name, &objects, &args.to_string())?;
    }
    content::register_post_type("product", &product(settings).to_string())?;
    content::register_post_type("product_variation", &variation().to_string())
}
