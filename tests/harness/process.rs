use std::collections::BTreeMap;
use std::fs::{self, File};
use std::io;
use std::net::{Ipv4Addr, SocketAddr, TcpListener};
use std::path::PathBuf;
use std::process::{Child, Command, Stdio};
use std::thread::sleep;
use std::time::{Duration, Instant};

use serde_json::json;
use uuid::Uuid;

use super::directory::TestDirectory;
use super::http::post_json;

const BIND_VARIABLE: &str = "TICKET_DESK_BIND";
const DATABASE_PATH_VARIABLE: &str = "TICKET_DESK_DATABASE_PATH";
const LOG_FILTER_VARIABLE: &str = "RUST_LOG";
pub const AGENT_EMAIL_VARIABLE: &str = "TICKET_DESK_AGENT_EMAIL";
pub const AGENT_PASSWORD_VARIABLE: &str = "TICKET_DESK_AGENT_PASSWORD";
const CONFIG_VARIABLES: [&str; 5] = [
    BIND_VARIABLE,
    DATABASE_PATH_VARIABLE,
    LOG_FILTER_VARIABLE,
    AGENT_EMAIL_VARIABLE,
    AGENT_PASSWORD_VARIABLE,
];
pub const AGENT_PASSWORD: &str = "agent-password-123";
const START_LIMIT: Duration = Duration::from_secs(20);
const EXIT_LIMIT: Duration = Duration::from_secs(20);
const STDOUT_LIMIT: Duration = Duration::from_secs(10);
const POLL_INTERVAL: Duration = Duration::from_millis(50);
const CREATED: u16 = 201;

pub struct Exit {
    pub code: Option<i32>,
    pub stderr: String,
}

pub struct Process {
    child: Child,
    address: SocketAddr,
    agent_email: String,
    agent_password: String,
    stdout_path: PathBuf,
    stderr_path: PathBuf,
}

impl Process {
    pub fn spawn(directory: &TestDirectory, overrides: &[(&str, Option<&str>)]) -> Self {
        let address = reserve_loopback_address();
        let default_agent_email = format!("agent-{}@example.com", Uuid::now_v7().simple());
        let stdout_path = directory
            .path()
            .join(format!("service-{}.stdout", Uuid::now_v7().simple()));
        let stdout = File::create(&stdout_path).expect("create the service stdout file");
        let stderr_path = directory
            .path()
            .join(format!("service-{}.stderr", Uuid::now_v7().simple()));
        let stderr = File::create(&stderr_path).expect("create the service stderr file");
        let mut variables: BTreeMap<&str, Option<String>> = BTreeMap::from([
            (BIND_VARIABLE, Some(address.to_string())),
            (
                DATABASE_PATH_VARIABLE,
                Some(directory.database_path().to_string_lossy().into_owned()),
            ),
            (AGENT_EMAIL_VARIABLE, Some(default_agent_email)),
            (AGENT_PASSWORD_VARIABLE, Some(AGENT_PASSWORD.to_owned())),
        ]);
        for &(name, value) in overrides {
            variables.insert(name, value.map(str::to_owned));
        }
        let agent_email = variables[AGENT_EMAIL_VARIABLE].clone().unwrap_or_default();
        let agent_password = variables[AGENT_PASSWORD_VARIABLE]
            .clone()
            .unwrap_or_default();
        let mut command = Command::new(env!("CARGO_BIN_EXE_ticket-desk"));
        for name in CONFIG_VARIABLES {
            command.env_remove(name);
        }
        for (name, value) in &variables {
            match value {
                Some(value) => command.env(name, value),
                None => command.env_remove(name),
            };
        }
        command
            .stdout(Stdio::from(stdout))
            .stderr(Stdio::from(stderr));
        let child = command.spawn().expect("start the service binary");
        Self {
            child,
            address,
            agent_email,
            agent_password,
            stdout_path,
            stderr_path,
        }
    }

    pub fn address(&self) -> SocketAddr {
        self.address
    }

    pub fn agent_email(&self) -> &str {
        &self.agent_email
    }

    pub fn stdout_lines(&self) -> Vec<String> {
        self.read_stdout().lines().map(str::to_owned).collect()
    }

    pub fn stderr_lines(&self) -> Vec<String> {
        self.read_stderr().lines().map(str::to_owned).collect()
    }

    pub fn wait_for_stdout_line(&mut self, mut matches: impl FnMut(&str) -> bool) {
        let deadline = Instant::now() + STDOUT_LIMIT;
        loop {
            if self.read_stdout().lines().any(&mut matches) {
                return;
            }
            assert!(
                Instant::now() < deadline,
                "no stdout line matched within {STDOUT_LIMIT:?}; stdout: {}",
                self.read_stdout()
            );
            sleep(POLL_INTERVAL);
        }
    }

    pub fn wait_until_serving(&mut self) {
        let deadline = Instant::now() + START_LIMIT;
        loop {
            if self.agent_signs_in() {
                return;
            }
            self.assert_still_running();
            assert!(
                Instant::now() < deadline,
                "the service did not serve within {START_LIMIT:?}; stderr: {}",
                self.read_stderr()
            );
            sleep(POLL_INTERVAL);
        }
    }

    pub fn wait_for_exit(&mut self) -> Exit {
        let deadline = Instant::now() + EXIT_LIMIT;
        loop {
            if let Some(status) = self.child.try_wait().expect("poll the service process") {
                return Exit {
                    code: status.code(),
                    stderr: self.read_stderr(),
                };
            }
            assert!(
                Instant::now() < deadline,
                "the service did not exit within {EXIT_LIMIT:?}"
            );
            sleep(POLL_INTERVAL);
        }
    }

    pub fn stop(&mut self) {
        self.kill_if_running().expect("stop the service process");
    }

    fn agent_signs_in(&self) -> bool {
        let credentials = json!({"email": self.agent_email, "password": self.agent_password});
        post_json(self.address, "/v1/sessions", &credentials)
            .is_ok_and(|response| response.status() == CREATED)
    }

    fn assert_still_running(&mut self) {
        if let Some(status) = self.child.try_wait().expect("poll the service process") {
            panic!(
                "the service exited with {status} before serving; stderr: {}",
                self.read_stderr()
            );
        }
    }

    fn kill_if_running(&mut self) -> io::Result<()> {
        if self.child.try_wait()?.is_none() {
            self.child.kill()?;
            self.child.wait()?;
        }
        Ok(())
    }

    fn read_stdout(&self) -> String {
        fs::read_to_string(&self.stdout_path).expect("read the service stdout")
    }

    fn read_stderr(&self) -> String {
        fs::read_to_string(&self.stderr_path).expect("read the service stderr")
    }
}

impl Drop for Process {
    fn drop(&mut self) {
        if let Err(error) = self.kill_if_running() {
            eprintln!("cannot stop the service process: {error}");
        }
    }
}

fn reserve_loopback_address() -> SocketAddr {
    let listener = TcpListener::bind((Ipv4Addr::LOCALHOST, 0)).expect("reserve a loopback port");
    listener.local_addr().expect("read the reserved address")
}
