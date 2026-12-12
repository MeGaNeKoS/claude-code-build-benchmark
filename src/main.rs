mod infrastructure;
mod runtime;
mod server;

use std::process::ExitCode;

#[tokio::main]
async fn main() -> ExitCode {
    match runtime::run().await {
        Ok(()) => ExitCode::SUCCESS,
        Err(_) => ExitCode::FAILURE,
    }
}
