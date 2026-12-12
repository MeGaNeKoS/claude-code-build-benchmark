mod infrastructure;
mod pkg;
mod repositories;
mod runtime;
mod server;
mod services;

use std::process::ExitCode;

#[tokio::main]
async fn main() -> ExitCode {
    match runtime::run().await {
        Ok(()) => ExitCode::SUCCESS,
        Err(_) => ExitCode::FAILURE,
    }
}
