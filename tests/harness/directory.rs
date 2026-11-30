use std::fs;
use std::path::{Path, PathBuf};

use uuid::Uuid;

const DATABASE_FILE_NAME: &str = "ticket-desk.db";

pub struct TestDirectory {
    path: PathBuf,
}

impl TestDirectory {
    pub fn create(test_name: &str) -> Self {
        let path = Path::new(env!("CARGO_TARGET_TMPDIR"))
            .join(format!("{test_name}-{}", Uuid::now_v7().simple()));
        fs::create_dir_all(&path).expect("create the test directory");
        Self { path }
    }

    pub fn path(&self) -> &Path {
        &self.path
    }

    pub fn database_path(&self) -> PathBuf {
        self.path.join(DATABASE_FILE_NAME)
    }
}

impl Drop for TestDirectory {
    fn drop(&mut self) {
        if let Err(error) = fs::remove_dir_all(&self.path) {
            eprintln!(
                "cannot remove the test directory {}: {error}",
                self.path.display()
            );
        }
    }
}
