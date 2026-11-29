use std::process::ExitCode;

#[tokio::main]
async fn main() -> ExitCode {
    match ticket_desk::app::run().await {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("{error}");
            ExitCode::from(1)
        }
    }
}
