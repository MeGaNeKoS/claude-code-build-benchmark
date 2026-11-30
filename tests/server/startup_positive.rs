use std::net::SocketAddr;
use std::path::Path;

use serde_json::json;
use uuid::Uuid;

use crate::harness::database::{Database, up_migration_count};
use crate::harness::directory::TestDirectory;
use crate::harness::http::{Response, post_json};
use crate::harness::process::Process;

const CUSTOMER_PASSWORD: &str = "customer-password-123";
const SUCCESSFUL_MIGRATIONS_SQL: &str = "SELECT COUNT(*) FROM _sqlx_migrations WHERE success = 1";

#[tokio::test]
async fn start_creates_the_database_and_keeps_data_across_a_restart() {
    let directory = TestDirectory::create("startup-positive");
    let database_path = directory.database_path();
    assert!(
        !database_path.exists(),
        "the database file exists before the first start"
    );
    let customer_email = format!("customer-{}@example.com", Uuid::now_v7().simple());

    let mut first = Process::spawn(&directory, &[]);
    first.wait_until_serving();
    assert!(
        database_path.exists(),
        "the first start did not create the database file"
    );
    let migrations_after_first_start = successful_migrations(&database_path).await;
    assert_eq!(
        migrations_after_first_start,
        up_migration_count() as i64,
        "one successful migration row per up migration"
    );

    let created = sign_up(first.address(), &customer_email);
    assert_eq!(created.status(), 201);
    assert_eq!(created.header("content-type"), Some("application/json"));
    assert_eq!(created.json()["email"], customer_email);
    assert_eq!(sign_in(first.address(), &customer_email).status(), 201);
    first.stop();

    let mut second = Process::spawn(&directory, &[]);
    second.wait_until_serving();
    assert_eq!(
        sign_in(second.address(), &customer_email).status(),
        201,
        "the customer signed up before the restart cannot sign in after it"
    );
    assert_eq!(
        successful_migrations(&database_path).await,
        migrations_after_first_start,
        "the restart changed the applied migrations"
    );
}

fn sign_up(address: SocketAddr, email: &str) -> Response {
    let body = json!({"email": email, "password": CUSTOMER_PASSWORD});
    post_json(address, "/v1/accounts", &body).expect("sign up over HTTP")
}

fn sign_in(address: SocketAddr, email: &str) -> Response {
    let body = json!({"email": email, "password": CUSTOMER_PASSWORD});
    post_json(address, "/v1/sessions", &body).expect("sign in over HTTP")
}

async fn successful_migrations(path: &Path) -> i64 {
    let database = Database::open(path).await;
    let count = database.count(SUCCESSFUL_MIGRATIONS_SQL).await;
    database.close().await;
    count
}
