// The same work as ../speed.bx, with Google's own libraries for Rust.
use google_cloud_auth::credentials::{CacheableResource, Credentials, service_account};
use google_cloud_secretmanager_v1::client::SecretManagerService;
use std::time::Instant;

const SCOPE: &str = "https://www.googleapis.com/auth/cloud-platform";
const ONE: &str = "projects/montreal-shop/secrets/db/versions/latest";

fn report(what: &str, started: Instant, count: usize, answer: usize) {
    let us = started.elapsed().as_nanos() as f64 / count as f64 / 1000.0;
    println!("{what}|Rust|{us:.4}|{answer}");
}

fn open(file: &str) -> Credentials {
    let key: serde_json::Value = serde_json::from_str(file).unwrap();
    service_account::Builder::new(key)
        .with_access_specifier(service_account::AccessSpecifier::from_scopes([SCOPE]))
        .build()
        .unwrap()
}

async fn header(c: &Credentials) -> usize {
    match c.headers(http::Extensions::new()).await.unwrap() {
        CacheableResource::New { data, .. } => data["authorization"].len(),
        CacheableResource::NotModified => 0,
    }
}

async fn call(api: &SecretManagerService) -> usize {
    let v = api.access_secret_version().set_name(ONE).send().await.unwrap();
    // The library has it decoded: the letters that were in base64.
    v.payload.unwrap().data.len().div_ceil(3) * 4
}

#[tokio::main]
async fn main() {
    let file = std::fs::read_to_string(std::env::var("BENCH_KEY").unwrap()).unwrap();
    let port = std::env::var("BENCH_PORT").unwrap();

    let (at, mut n) = (Instant::now(), 0);
    for _ in 0..200 {
        n += (header(&open(&file)).await > 400) as usize;
    }
    report("a key file to a signed token", at, 200, n);

    let creds = open(&file);
    header(&creds).await;
    let (at, mut n) = (Instant::now(), 0);
    for _ in 0..200_000 {
        n += (header(&creds).await > 400) as usize;
    }
    report("the headers with a kept token", at, 200_000, n);

    let api = SecretManagerService::builder()
        .with_endpoint(format!("http://127.0.0.1:{port}"))
        .with_credentials(creds)
        .build()
        .await
        .unwrap();
    call(&api).await;

    let (at, mut n) = (Instant::now(), 0);
    for _ in 0..5_000 {
        n += call(&api).await;
    }
    report("a small call", at, 5_000, n);

    let (at, mut n) = (Instant::now(), 0);
    for _ in 0..5_000 {
        let e = api
            .get_secret()
            .set_name("projects/montreal-shop/secrets/gone")
            .send()
            .await
            .unwrap_err();
        let status = e.status().unwrap();
        if let Some(google_cloud_gax::error::rpc::StatusDetails::ErrorInfo(i)) = status.details.first() {
            n += (i.reason == "RESOURCE_NOT_FOUND") as usize;
        }
    }
    report("a call that fails (404)", at, 5_000, n);

    let (at, mut n) = (Instant::now(), 0);
    for _ in 0..300 {
        let all = api.list_secrets().set_parent("projects/montreal-shop").send().await.unwrap();
        n += all.secrets.len() + all.secrets[999].labels["city"].len();
    }
    report("a list of 1,000 secrets", at, 300, n);

    let at = Instant::now();
    let mut tasks = Vec::new();
    for _ in 0..32 {
        let api = api.clone();
        tasks.push(tokio::spawn(async move {
            let mut n = 0;
            for _ in 0..1_000 {
                n += call(&api).await;
            }
            n
        }));
    }
    let mut n = 0;
    for t in tasks {
        n += t.await.unwrap();
    }
    report("a small call, 32 at a time", at, 32_000, n);
}
