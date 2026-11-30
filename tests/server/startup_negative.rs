use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;

struct RefusedStart {
    name: &'static str,
    variable: &'static str,
    value: String,
    expected_text: Vec<String>,
}

#[test]
fn bad_startup_config_exits_before_listening() {
    let directory = TestDirectory::create("startup-negative");
    let missing_path = directory
        .path()
        .join("missing-directory")
        .join("ticket-desk.db")
        .to_string_lossy()
        .into_owned();
    let cases = [
        RefusedStart {
            name: "bind is not a socket address",
            variable: "TICKET_DESK_BIND",
            value: "not-an-address".to_owned(),
            expected_text: vec![
                "TICKET_DESK_BIND".to_owned(),
                "is not a socket address".to_owned(),
            ],
        },
        RefusedStart {
            name: "database path is empty",
            variable: "TICKET_DESK_DATABASE_PATH",
            value: String::new(),
            expected_text: vec![
                "TICKET_DESK_DATABASE_PATH".to_owned(),
                "must not be empty".to_owned(),
            ],
        },
        RefusedStart {
            name: "database directory does not exist",
            variable: "TICKET_DESK_DATABASE_PATH",
            value: missing_path.clone(),
            expected_text: vec!["cannot open database".to_owned(), missing_path],
        },
    ];
    for case in cases {
        let mut process = Process::spawn(&directory, &[(case.variable, Some(case.value.as_str()))]);
        let exit = process.wait_for_exit();
        assert_eq!(exit.code, Some(1), "{}: exit code", case.name);
        for text in &case.expected_text {
            assert!(
                exit.stderr.contains(text),
                "{}: stderr does not contain `{text}`; stderr: {}",
                case.name,
                exit.stderr
            );
        }
    }
}
