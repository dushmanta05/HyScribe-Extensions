// SPDX-License-Identifier: AGPL-3.0-or-later

//! The parts of `WP_List_Table` CFDB7's two lists print, byte for byte as
//! WordPress 7.2 prints them, its strings in English.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_attr;

use crate::php::{self, Val};
use crate::site::Site;
use crate::url::{Url, esc_url};

/// `wp_removable_query_args()`.
const REMOVABLE: [&str; 29] = [
    "activate",
    "activated",
    "admin_email_remind_later",
    "admin_email_updated",
    "approved",
    "core-major-auto-updates-saved",
    "deactivate",
    "delete_count",
    "deleted",
    "disabled",
    "doing_wp_cron",
    "enabled",
    "error",
    "hotkeys_highlight_first",
    "hotkeys_highlight_last",
    "ids",
    "locked",
    "message",
    "network_admin_email_updated",
    "same",
    "saved",
    "settings-updated",
    "skipped",
    "spammed",
    "trashed",
    "unspammed",
    "untrashed",
    "updated",
    "wp-post-new-reload",
];

/// The list's only sortable column, which sorts descending first.
pub const SORTED: &str = "form-date";

/// A list as `prepare_items()` left it.
pub struct Table<'a> {
    /// The request and the site.
    pub site: &'a dyn Site,
    /// `_args['singular']`.
    pub singular: &'a str,
    /// `_args['plural']`.
    pub plural: &'a str,
    /// `get_columns()`: each key and label.
    pub columns: Vec<(String, String)>,
    /// Whether `form-date` sorts.
    pub sortable: bool,
    /// `items`, each an array by column.
    pub items: Vec<Val>,
    /// `total_items`.
    pub total: u64,
    /// `per_page`.
    pub per_page: u64,
    /// What `bulk_actions()` prints above and below the list.
    pub bulk: [String; 2],
}

/// `number_format_i18n( $n )` in English.
pub fn number(n: u64) -> String {
    let digits = n.to_string();
    let mut out = String::new();
    for (at, digit) in digits.chars().enumerate() {
        if at > 0 && (digits.len() - at).is_multiple_of(3) {
            out.push(',');
        }
        out.push(digit);
    }
    out
}

/// `absint( $_REQUEST['paged'] )`, 0 when not given.
pub fn paged(site: &dyn Site) -> u64 {
    site.request("paged")
        .map_or(0, |n| php::intval(&n).unsigned_abs())
}

/// `wp_nonce_field( $action )`.
pub fn nonce_field(site: &dyn Site, action: &str) -> String {
    let referer = Url::parse(&site.request_uri()).without(&["_wp_http_referer"]);
    format!(
        "<input type=\"hidden\" id=\"_wpnonce\" name=\"_wpnonce\" value=\"{}\" /><input type=\"hidden\" name=\"_wp_http_referer\" value=\"{}\" />",
        site.nonce(action),
        esc_url(&referer.text())
    )
}

impl Table<'_> {
    fn pages(&self) -> u64 {
        self.total.div_ceil(self.per_page)
    }

    /// `get_pagenum()` once the pagination is set.
    fn current(&self) -> u64 {
        paged(self.site).min(self.pages()).max(1)
    }

    fn has_items(&self) -> bool {
        !self.items.is_empty()
    }

    fn primary(&self) -> &str {
        let mut keys = self.columns.iter().map(|(key, _)| key.as_str());
        keys.find(|key| *key != "cb").unwrap_or_default()
    }

    /// The page's URL, at the site's origin, without `remove`.
    fn here(&self, remove: &[&str]) -> Url {
        Url::parse(&format!(
            "{}{}",
            self.site.origin(),
            self.site.request_uri()
        ))
        .without(remove)
    }

    /// `pagination( $which )`.
    fn pagination(&self, which: &str) -> String {
        if self.total == 0 {
            return "<div class=\"tablenav-pages no-pages\"><span class=\"displaying-num\">0 items</span></div>".into();
        }
        let (pages, current) = (self.pages(), self.current());
        let url = self.here(&REMOVABLE);
        let link = |class: &str, label: &str, glyph: &str, url: Url| {
            format!(
                "<a class='{class} button' href='{}'><span class='screen-reader-text'>{label}</span><span aria-hidden='true'>{glyph}</span></a>",
                esc_url(&url.text())
            )
        };
        let off = |glyph: &str| {
            format!(
                "<span class=\"tablenav-pages-navspan button disabled\" aria-hidden=\"true\">{glyph}</span>"
            )
        };
        let to = |n: u64| url.with(&[("paged", &n.to_string())]);
        let mut links = Vec::new();
        match current {
            1 => links.extend([off("&laquo;"), off("&lsaquo;")]),
            _ => links.extend([
                link(
                    "first-page",
                    "First page",
                    "&laquo;",
                    url.without(&["paged"]),
                ),
                link("prev-page", "Previous page", "&lsaquo;", to(current - 1)),
            ]),
        }
        let total = format!("<span class='total-pages'>{}</span>", number(pages));
        links.push(match which {
            "bottom" => format!(
                "<span class=\"screen-reader-text\">Current Page</span><span id=\"table-paging\" class=\"paging-input\"><span class=\"tablenav-paging-text\">{current} of {total}</span></span>"
            ),
            _ => format!(
                "<span class=\"paging-input\"><label for=\"current-page-selector\" class=\"screen-reader-text\">Current Page</label><input class='current-page' id='current-page-selector' type='text'\n\t\t\t\t\tname='paged' value='{current}' size='{}' aria-describedby='table-paging' /><span class='tablenav-paging-text'> of {total}</span></span>",
                pages.to_string().len()
            ),
        });
        match current == pages {
            true => links.extend([off("&rsaquo;"), off("&raquo;")]),
            false => links.extend([
                link("next-page", "Next page", "&rsaquo;", to(current + 1)),
                link("last-page", "Last page", "&raquo;", to(pages)),
            ]),
        }
        let items = match self.total {
            1 => "1 item".into(),
            n => format!("{} items", number(n)),
        };
        let class = if pages < 2 { " one-page" } else { "" };
        format!(
            "<div class='tablenav-pages{class}'><span class=\"displaying-num\">{items}</span>\n<span class='pagination-links'>{}</span></div>",
            links.join("\n")
        )
    }

    /// `print_column_headers( $with_id )`, the select all box numbered
    /// `counter`.
    fn headers(&self, with_id: bool, counter: u32) -> String {
        let current = self.here(&["paged"]);
        let orderby = self.site.get("orderby").unwrap_or_default();
        let order = match self.site.get("order").as_deref() {
            Some("desc") => "desc",
            _ => "asc",
        };
        let mut out = String::new();
        for (key, label) in &self.columns {
            let mut class = Vec::from(["manage-column".to_string(), format!("column-{key}")]);
            if key == "form_id" {
                class.push("hidden".into());
            }
            if key == "cb" {
                class.push("check-column".into());
            } else if ["posts", "comments", "links"].contains(&key.as_str()) {
                class.push("num".into());
            }
            if key == self.primary() {
                class.push("column-primary".into());
            }
            let mut name = label.clone();
            if key == "cb" && !label.is_empty() {
                name = format!(
                    "<input id=\"cb-select-all-{counter}\" type=\"checkbox\" />\n\t\t\t<label for=\"cb-select-all-{counter}\"><span class=\"screen-reader-text\">Select All</span></label>"
                );
            }
            let mut aria = "";
            if self.sortable && key == SORTED {
                let (next, text) = match orderby == SORTED {
                    true => {
                        class.extend(["sorted".into(), order.into()]);
                        aria = match order {
                            "asc" => " aria-sort=\"ascending\"",
                            _ => " aria-sort=\"descending\"",
                        };
                        let next = if order == "asc" { "desc" } else { "asc" };
                        (next, String::new())
                    }
                    false => {
                        class.extend(["sortable".into(), "asc".into()]);
                        let text = " <span class=\"screen-reader-text\">Sort descending.</span>";
                        ("desc", text.into())
                    }
                };
                let href = current.with(&[("orderby", SORTED), ("order", next)]);
                name = format!(
                    "<a href=\"{}\"><span>{name}</span><span class=\"sorting-indicators\"><span class=\"sorting-indicator asc\" aria-hidden=\"true\"></span><span class=\"sorting-indicator desc\" aria-hidden=\"true\"></span></span>{text}</a>",
                    esc_url(&href.text())
                );
            }
            let (tag, scope) = match key.as_str() {
                "cb" => ("td", ""),
                _ => ("th", "scope=\"col\""),
            };
            let id = if with_id {
                format!("id='{key}'")
            } else {
                String::new()
            };
            let class = class.join(" ");
            out.push_str(&format!(
                "<{tag} {scope} {id} class='{class}' {aria} >{name}</{tag}>"
            ));
        }
        out
    }

    /// `single_row( $item )`.
    fn row(&self, item: &Val) -> String {
        let mut out = String::from("<tr>");
        let primary = self.primary();
        for (key, label) in &self.columns {
            let value = item.get(key).map(Val::text).unwrap_or_default();
            if key == "cb" {
                let id = item.get("form_id").map(Val::text).unwrap_or_default();
                out.push_str(&format!(
                    "<td class=\"check-column\"><input type=\"checkbox\" name=\"{}[]\" value=\"{id}\" /></td>",
                    self.singular
                ));
                continue;
            }
            let mut classes = format!("{key} column-{key}");
            let is_primary = key == primary;
            if is_primary {
                classes.push_str(" has-row-actions column-primary");
            }
            if key == "form_id" {
                classes.push_str(" hidden");
            }
            let colname = esc_attr(&self.site.strip_tags(label));
            let (tag, scope, toggle) = match is_primary {
                true => (
                    "th",
                    " scope=\"row\"",
                    "<button type=\"button\" class=\"toggle-row\"><span class=\"screen-reader-text\">Show more details</span></button>",
                ),
                false => ("td", "", ""),
            };
            out.push_str(&format!(
                "<{tag} class='{classes}' data-colname=\"{colname}\"{scope}>{value}{toggle}</{tag}>"
            ));
        }
        out.push_str("</tr>");
        out
    }

    /// `display_tablenav( $which )`.
    fn tablenav(&self, which: &str, bulk: &str) -> String {
        if which == "bottom" && !self.has_items() {
            return String::new();
        }
        let mut out = String::new();
        if which == "top" {
            out.push_str(&nonce_field(self.site, &format!("bulk-{}", self.plural)));
        }
        let hidden = if self.has_items() { "" } else { " hidden" };
        out.push_str(&format!(
            "\t<div class=\"tablenav {which}\">\n\n\t\t\t\t<div class=\"alignleft actions bulkactions{hidden}\">\n\t\t\t{bulk}\t\t</div>\n\t\t{}\n\t\t<br class=\"clear\" />\n\t</div>\n\t\t",
            self.pagination(which)
        ));
        out
    }

    /// `display()`.
    pub fn display(&self) -> String {
        let [top, bottom] = &self.bulk;
        let rows = match self.has_items() {
            true => self.items.iter().map(|item| self.row(item)).collect(),
            false => {
                let hidden = self.columns.iter().filter(|(key, _)| key == "form_id");
                format!(
                    "<tr class=\"no-items\"><td class=\"colspanchange\" colspan=\"{}\">No items found.</td></tr>",
                    self.columns.len() - hidden.count()
                )
            }
        };
        let lists = match self.singular {
            "" => String::new(),
            singular => format!(" data-wp-lists='list:{singular}'"),
        };
        format!(
            "{}<table class=\"wp-list-table widefat fixed striped table-view-list {}\">\n\t\t\t<thead>\n\t<tr>\n\t\t{}\t</tr>\n\t</thead>\n\n\t<tbody id=\"the-list\"\n\t\t{lists}\t\t>\n\t\t{rows}\t</tbody>\n\n\t<tfoot>\n\t<tr>\n\t\t{}\t</tr>\n\t</tfoot>\n\n</table>\n\t\t{}",
            self.tablenav("top", top),
            self.plural,
            self.headers(true, 1),
            self.headers(false, 2),
            self.tablenav("bottom", bottom),
        )
    }
}

#[cfg(test)]
mod tests;
