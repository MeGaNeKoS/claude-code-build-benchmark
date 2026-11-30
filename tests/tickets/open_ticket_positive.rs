use serde_json::json;

use crate::harness::caller::{
    TICKETS_PATH, customer_token, get_with_token, post_ticket, sign_up_customer,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::records::account_rows_by_email;
use crate::harness::values::{parse_utc, sorted_keys};

const TICKET_KEYS: [&str; 10] = [
    "assigned_to",
    "closed_at",
    "created_at",
    "description",
    "id",
    "opened_by",
    "resolved_at",
    "status",
    "title",
    "updated_at",
];
const OPEN_STATUS: &str = "open";
const TITLE_CHARS: usize = 200;
const DESCRIPTION_CHARS: usize = 10_000;
const ACCOUNT_ID_COLUMN: usize = 0;

struct OpenCase {
    label: &'static str,
    title: String,
    description: String,
    expected_title: String,
    expected_description: String,
}

fn padded_case() -> OpenCase {
    OpenCase {
        label: "padded title and description",
        title: "  Printer down  ".to_owned(),
        description: "  It is on fire  ".to_owned(),
        expected_title: "Printer down".to_owned(),
        expected_description: "It is on fire".to_owned(),
    }
}

fn limit_case() -> OpenCase {
    let title = format!("{}é", "a".repeat(TITLE_CHARS - 1));
    let description = "d".repeat(DESCRIPTION_CHARS);
    OpenCase {
        label: "title of 200 characters with non ASCII and a 10,000 character description",
        expected_title: title.clone(),
        expected_description: description.clone(),
        title,
        description,
    }
}

#[tokio::test]
async fn a_customer_opens_a_ticket() {
    let directory = TestDirectory::create("tickets-open-positive");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let database = directory.database_path();

    for case in [padded_case(), limit_case()] {
        let (email, _) = sign_up_customer(process.address());
        let token = customer_token(process.address(), &email);
        let accounts = account_rows_by_email(&database, &email).await;
        let opened_by = accounts[0][ACCOUNT_ID_COLUMN].clone();

        let body = json!({"title": case.title, "description": case.description});
        let created = post_ticket(process.address(), Some(&format!("Bearer {token}")), &body);
        assert_eq!(created.status(), 201, "{}: open", case.label);
        let created_body = created.json();

        assert_eq!(
            sorted_keys(&created_body),
            TICKET_KEYS,
            "{}: body keys",
            case.label
        );
        assert_eq!(
            created_body["title"],
            json!(case.expected_title),
            "{}: title",
            case.label
        );
        assert_eq!(
            created_body["description"],
            json!(case.expected_description),
            "{}: description",
            case.label
        );
        assert_eq!(
            created_body["status"],
            json!(OPEN_STATUS),
            "{}: status",
            case.label
        );
        assert_eq!(
            created_body["opened_by"],
            json!(opened_by),
            "{}: opened_by",
            case.label
        );
        for unset in ["assigned_to", "resolved_at", "closed_at"] {
            assert!(
                created_body[unset].is_null(),
                "{}: {unset} is not null",
                case.label
            );
        }
        assert_eq!(
            created_body["created_at"], created_body["updated_at"],
            "{}: created_at and updated_at",
            case.label
        );
        let created_at = created_body["created_at"]
            .as_str()
            .expect("created_at is a string");
        parse_utc(created_at);

        let id = created_body["id"].as_str().expect("the body has an id");
        let read = get_with_token(process.address(), &format!("{TICKETS_PATH}/{id}"), &token);
        assert_eq!(read.status(), 200, "{}: read", case.label);
        assert_eq!(
            read.json(),
            created_body,
            "{}: the read differs from the 201",
            case.label
        );
    }
}
