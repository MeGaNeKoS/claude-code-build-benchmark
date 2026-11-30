use serde_json::Value;

use super::caller::item_ids;

const MAX_PAGES: usize = 20;

pub struct Page {
    pub ids: Vec<String>,
    pub next_cursor: Option<String>,
}

pub fn walk_pages(mut fetch: impl FnMut(&[(&str, &str)]) -> Value, limit: &str) -> Vec<Page> {
    let mut pages = Vec::new();
    let mut cursor: Option<String> = None;
    loop {
        assert!(
            pages.len() < MAX_PAGES,
            "the listing did not end within {MAX_PAGES} pages"
        );
        let mut query = vec![("limit", limit)];
        if let Some(value) = cursor.as_deref() {
            query.push(("cursor", value));
        }
        let listing = fetch(&query);
        let next_cursor = listing["next_cursor"].as_str().map(str::to_owned);
        pages.push(Page {
            ids: item_ids(&listing),
            next_cursor: next_cursor.clone(),
        });
        match next_cursor {
            Some(next) => cursor = Some(next),
            None => return pages,
        }
    }
}
