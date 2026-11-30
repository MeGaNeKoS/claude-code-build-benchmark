use std::sync::Barrier;
use std::thread;

use super::http::Response;

pub const REPETITIONS: usize = 20;

pub type Call<'a> = Box<dyn FnOnce() -> Response + Send + 'a>;

pub fn send_at_once(calls: Vec<Call<'_>>) -> Vec<Response> {
    let start = Barrier::new(calls.len());
    thread::scope(|scope| {
        let handles: Vec<_> = calls
            .into_iter()
            .map(|call| {
                let start = &start;
                scope.spawn(move || {
                    start.wait();
                    call()
                })
            })
            .collect();
        handles
            .into_iter()
            .map(|handle| handle.join().expect("a concurrent request thread"))
            .collect()
    })
}
