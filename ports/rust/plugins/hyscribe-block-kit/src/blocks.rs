// SPDX-License-Identifier: AGPL-3.0-or-later

//! The blocks ported and the assets their `block.json` names, with the
//! handles `register_block_style_handle()` and `register_block_script_handle()`
//! give the files.

/// A block whose `style` is one file of its folder.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Block {
    /// Its name.
    pub name: &'static str,
    /// `get_label()`, the name its disabled notice shows.
    pub label: &'static str,
    /// The handle of its stylesheet: `-style`, with the place of the file
    /// in a `style` list from the second on.
    pub style: &'static str,
    /// Its stylesheet, in the package's `public/`.
    pub src: &'static str,
}

/// `getwid/media-text-slider`, whose `style` lists `animate`, `slick`,
/// `slick-theme` and its file, fourth.
pub const SLIDER: Block = Block {
    name: "getwid/media-text-slider",
    label: "Media & Text Slider",
    style: "getwid-media-text-slider-style-4",
    src: "assets/blocks/media-text-slider/media-text-slider/style-index.css",
};

/// `getwid/testimonial`.
pub const TESTIMONIAL: Block = Block {
    name: "getwid/testimonial",
    label: "Testimonial",
    style: "getwid-testimonial-style",
    src: "assets/blocks/testimonial/style-index.css",
};

/// `getwid/banner`.
pub const BANNER: Block = Block {
    name: "getwid/banner",
    label: "Banner",
    style: "getwid-banner-style",
    src: "assets/blocks/banner/style-index.css",
};

/// The slider's `viewScript` file, third in its list after `jquery` and
/// `slick`, with the dependencies and version of its `view.asset.php`.
pub const SLIDER_VIEW: (&str, &str, &str) = (
    "getwid-media-text-slider-view-script-3",
    "assets/blocks/media-text-slider/media-text-slider/view.js",
    "d8ca71cc1ae7f7abeaec",
);

/// The stylesheets `ScriptsManager::enqueue_block_assets()` registers that
/// the slider's `style` names, in the order registered: handle, file and
/// version.
pub const VENDOR_STYLES: [(&str, &str, &str); 3] = [
    ("slick", "vendors/slick/slick/slick.min.css", "1.9.0"),
    (
        "slick-theme",
        "vendors/slick/slick/slick-theme.min.css",
        "1.9.0",
    ),
    ("animate", "vendors/animate.css/animate.min.css", "3.7.0"),
];

/// The same in the order the slider's `style` lists them.
pub const SLIDER_STYLES: [(&str, &str, &str); 3] =
    [VENDOR_STYLES[2], VENDOR_STYLES[0], VENDOR_STYLES[1]];
