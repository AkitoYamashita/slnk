mod display;

use serde_yaml_ng::{Mapping, Value};
use std::{
    env,
    ffi::OsString,
    fs,
    io::{self, IsTerminal, Write},
    path::{Component, Path, PathBuf},
};

type Result<T> = std::result::Result<T, String>;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Os {
    Windows,
    Mac,
    Linux,
    Unknown,
}
impl Os {
    pub fn current() -> Self {
        if cfg!(windows) {
            Self::Windows
        } else if cfg!(target_os = "macos") {
            Self::Mac
        } else if cfg!(target_os = "linux") {
            Self::Linux
        } else {
            Self::Unknown
        }
    }
    fn name(self) -> &'static str {
        match self {
            Self::Windows => "windows",
            Self::Mac => "mac",
            Self::Linux => "linux",
            Self::Unknown => "unknown",
        }
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Action {
    Status,
    Install,
    Uninstall,
}

#[derive(Debug)]
pub struct Options {
    pub action: Action,
    pub force: bool,
    pub group: Option<String>,
    pub config: Option<PathBuf>,
    pub help: bool,
    pub version: bool,
}
impl Options {
    pub fn parse(args: impl IntoIterator<Item = OsString>) -> Result<Self> {
        let mut out = Self {
            action: Action::Status,
            force: false,
            group: None,
            config: None,
            help: false,
            version: false,
        };
        let mut command = false;
        let mut args = args.into_iter();
        while let Some(arg) = args.next() {
            match arg.to_str() {
                Some("--config") => {
                    if out.config.is_some() {
                        return Err("duplicate --config".into());
                    }
                    out.config = Some(PathBuf::from(
                        args.next().ok_or("--config requires a path")?,
                    ));
                }
                Some("-h" | "--help") => out.help = true,
                Some("help") if !command => {
                    out.help = true;
                    command = true;
                }
                Some("--version" | "-V") => out.version = true,
                Some("version") if !command => {
                    out.version = true;
                    command = true;
                }
                Some("-f") => out.force = true,
                Some(s) if s.starts_with('-') => return Err(format!("unknown option: {s}")),
                Some(s) if !command => {
                    out.action = match s {
                        "status" => Action::Status,
                        "install" => Action::Install,
                        "uninstall" => Action::Uninstall,
                        _ => return Err(format!("unknown command: {s}")),
                    };
                    command = true;
                }
                Some(s) if out.group.is_none() => out.group = Some(s.to_owned()),
                _ => return Err("unexpected argument (expected one group)".into()),
            }
        }
        if out.force && out.action != Action::Uninstall {
            return Err("-f is only supported by uninstall".into());
        }
        Ok(out)
    }
}

pub fn home_dir() -> Result<PathBuf> {
    // WindowsではGit Bashの /c/... 形式のHOMEよりネイティブのユーザーパスを優先する。
    let keys: &[&str] = if cfg!(windows) {
        &["USERPROFILE", "HOME"]
    } else {
        &["HOME"]
    };
    keys.iter()
        .find_map(|key| {
            env::var_os(key)
                .filter(|s| !s.is_empty())
                .map(PathBuf::from)
        })
        .ok_or_else(|| "home directory is unavailable".into())
}

pub fn expand_path(value: &str, home: &Path) -> PathBuf {
    if let Some(rest) = value.strip_prefix("~/") {
        return home.join(rest);
    }
    #[cfg(windows)]
    {
        // Git Bashで設定したドライブ絶対パスもネイティブパスとして扱う。
        let b = value.as_bytes();
        if b.len() >= 3 && b[0] == b'/' && b[1].is_ascii_alphabetic() && b[2] == b'/' {
            return PathBuf::from(format!("{}:/{}", b[1] as char, &value[3..]));
        }
    }
    PathBuf::from(value)
}

#[derive(Debug, Clone)]
pub struct Entry {
    pub group: String,
    pub src: PathBuf,
    pub via: Option<PathBuf>,
    pub dest: PathBuf,
}

fn field(map: &Mapping, key: &str, os: Os) -> Result<Option<String>> {
    let value = map
        .get(Value::String(format!("{key}@{}", os.name())))
        .filter(|v| !v.is_null() && **v != Value::Bool(false))
        .or_else(|| map.get(Value::String(key.into())));
    match value {
        None | Some(Value::Null) | Some(Value::Bool(false)) => Ok(None),
        Some(Value::String(s)) if !s.is_empty() => Ok(Some(s.clone())),
        _ => Err(format!("{key} must be a non-empty string")),
    }
}

pub fn parse_config(text: &str, os: Os, home: &Path, group: Option<&str>) -> Result<Vec<Entry>> {
    let mut root: Value =
        serde_yaml_ng::from_str(text).map_err(|e| format!("invalid YAML: {e}"))?;
    root.apply_merge()
        .map_err(|e| format!("invalid YAML merge: {e}"))?;
    let groups = root
        .as_mapping()
        .ok_or("config must be a mapping of groups to lists")?;
    if let Some(group) = group {
        if !groups.contains_key(Value::String(group.into())) {
            return Err(format!("unknown group: {group}"));
        }
    }
    let mut entries = Vec::new();
    for (name, values) in groups {
        let name = name.as_str().ok_or("group name must be a string")?;
        if group.is_some_and(|wanted| wanted != name) {
            continue;
        }
        if values.is_null() {
            continue;
        }
        let list = values
            .as_sequence()
            .ok_or_else(|| format!("group {name} must be a list"))?;
        for (index, value) in list.iter().enumerate() {
            let result = (|| {
                let map = value.as_mapping().ok_or("entry must be a mapping")?;
                let src = field(map, "src", os)?;
                let dest = field(map, "dest", os)?;
                // 当該OSにsrc/destが無ければ従来と同じく対象外にする。
                if let (Some(src), Some(dest)) = (src, dest) {
                    let via = field(map, "via", os)?.map(|v| expand_path(&v, home));
                    entries.push(Entry {
                        group: name.into(),
                        src: expand_path(&src, home),
                        via,
                        dest: expand_path(&dest, home),
                    });
                }
                Ok::<(), String>(())
            })();
            result.map_err(|e| format!("{name}[{index}]: {e}"))?;
        }
    }
    Ok(entries)
}

fn metadata(path: &Path) -> Result<Option<fs::Metadata>> {
    match fs::symlink_metadata(path) {
        Ok(m) => Ok(Some(m)),
        Err(e) if e.kind() == io::ErrorKind::NotFound => Ok(None),
        Err(e) => Err(format!("{}: {e}", path.display())),
    }
}

fn is_directory_link(path: &Path, meta: &fs::Metadata) -> bool {
    #[cfg(windows)]
    if junction::exists(path).unwrap_or(false) {
        return true;
    }
    let _ = path;
    meta.file_type().is_symlink()
}

fn matches_link(link: &Path, target: &Path) -> bool {
    #[cfg(windows)]
    {
        if junction::exists(link).unwrap_or(false) {
            return junction::get_target(link)
                .ok()
                .zip(
                    fs::canonicalize(target)
                        .or_else(|_| std::path::absolute(target))
                        .ok(),
                )
                .is_some_and(|(a, b)| comparable(&a) == comparable(&b));
        }
        if fs::symlink_metadata(link).is_ok_and(|m| m.is_file() && !m.file_type().is_symlink()) {
            // 同じパスをリンクと誤認して削除しない。内容比較ではなくファイルIDを使う。
            return fs::canonicalize(link)
                .ok()
                .zip(
                    fs::canonicalize(target)
                        .or_else(|_| std::path::absolute(target))
                        .ok(),
                )
                .is_some_and(|(a, b)| {
                    comparable(&a) != comparable(&b)
                        && same_file::is_same_file(link, target).unwrap_or(false)
                });
        }
    }
    fs::read_link(link).is_ok_and(|actual| comparable(&actual) == comparable(target))
}
fn comparable(path: &Path) -> PathBuf {
    #[cfg(windows)]
    {
        let s = path.to_string_lossy().replace('/', "\\");
        if let Some(rest) = s.strip_prefix("\\\\?\\UNC\\") {
            return PathBuf::from(format!("\\\\{rest}"));
        }
        PathBuf::from(s.strip_prefix("\\\\?\\").unwrap_or(&s))
    }
    #[cfg(not(windows))]
    path.to_path_buf()
}

#[cfg(windows)]
fn windows_link_result(target: &Path, link: &Path, result: io::Result<()>) -> io::Result<()> {
    match result {
        // ERROR_PRIVILEGE_NOT_HELD の場合だけ代替する。アクセス拒否などは隠さない。
        Err(error) if error.raw_os_error() == Some(1314) => {
            if target.is_dir() {
                junction::create(fs::canonicalize(target)?, link)
            } else {
                fs::hard_link(target, link)
            }.map_err(|fallback| io::Error::new(fallback.kind(), format!(
                "symlink privilege unavailable; fallback failed: {fallback} (files require the same volume; directories require junction support)"
            )))
        }
        other => other,
    }
}

fn create_link(target: &Path, link: &Path) -> Result<()> {
    if let Some(parent) = link.parent().filter(|p| !p.as_os_str().is_empty()) {
        fs::create_dir_all(parent).map_err(|e| format!("{}: {e}", parent.display()))?;
    }
    #[cfg(unix)]
    let result = std::os::unix::fs::symlink(target, link);
    #[cfg(windows)]
    let result = if target.is_dir() {
        std::os::windows::fs::symlink_dir(target, link)
    } else {
        std::os::windows::fs::symlink_file(target, link)
    };
    #[cfg(windows)]
    let result = windows_link_result(target, link, result);
    #[cfg(not(any(unix, windows)))]
    let result: io::Result<()> = Err(io::Error::new(
        io::ErrorKind::Unsupported,
        "symlinks unsupported",
    ));
    result.map_err(|e| {
        format!(
            "cannot link {} -> {}: {e}{}",
            link.display(),
            target.display(),
            if cfg!(windows) {
                " (Windows requires Developer Mode or symlink privileges)"
            } else {
                ""
            }
        )
    })
}

#[derive(PartialEq)]
enum LinkResult {
    Linked,
    Skip,
    Exists,
}

fn ensure_link(target: &Path, link: &Path) -> Result<LinkResult> {
    match metadata(link)? {
        Some(m) if is_directory_link(link, &m) || matches_link(link, target) => {
            Ok(LinkResult::Skip)
        }
        Some(_) => Ok(LinkResult::Exists),
        None => {
            create_link(target, link)?;
            Ok(LinkResult::Linked)
        }
    }
}
fn remove(path: &Path, meta: &fs::Metadata) -> Result<()> {
    // ディレクトリへのリンクはリンク自体だけを削除し、実体を再帰削除しない。
    #[cfg(windows)]
    if junction::exists(path).unwrap_or(false) {
        return junction::delete(path)
            .and_then(|()| fs::remove_dir(path))
            .map_err(|e| format!("cannot remove {}: {e}", path.display()));
    }
    let result = if meta.file_type().is_symlink() {
        #[cfg(windows)]
        {
            use std::os::windows::fs::FileTypeExt;
            if meta.file_type().is_symlink_dir() {
                fs::remove_dir(path)
            } else {
                fs::remove_file(path)
            }
        }
        #[cfg(not(windows))]
        {
            fs::remove_file(path)
        }
    } else if meta.is_dir() {
        fs::remove_dir_all(path)
    } else {
        fs::remove_file(path)
    };
    result.map_err(|e| format!("cannot remove {}: {e}", path.display()))
}

fn absolute(path: &Path, cwd: &Path) -> PathBuf {
    let path = if path.is_absolute() {
        path.to_path_buf()
    } else {
        cwd.join(path)
    };
    let mut normalized = PathBuf::new();
    for c in path.components() {
        match c {
            Component::CurDir => {}
            Component::ParentDir => {
                normalized.pop();
            }
            _ => normalized.push(c.as_os_str()),
        }
    }
    normalized
}

fn validate_force(entries: &[Entry], home: &Path, cwd: &Path) -> Result<()> {
    // -fでもホーム/ルート/設定内のソースを巻き込む削除は拒否する。
    for e in entries {
        for path in std::iter::once(&e.dest).chain(e.via.iter()) {
            let p = absolute(path, cwd);
            if p.parent().is_none() || p == absolute(home, cwd) || p == absolute(cwd, cwd) {
                return Err(format!("refusing unsafe force removal: {}", path.display()));
            }
            for entry in entries {
                if absolute(&entry.src, cwd).starts_with(&p) {
                    return Err(format!(
                        "force removal would delete a configured source: {}",
                        path.display()
                    ));
                }
            }
            if metadata(path)?.is_some_and(|m| !is_directory_link(path, &m)) {
                let resolved = fs::canonicalize(&p).unwrap_or_else(|_| p.clone());
                for entry in entries {
                    let src = absolute(&entry.src, cwd);
                    let source = fs::canonicalize(&src).unwrap_or(src.clone());
                    if src.starts_with(&p) || source.starts_with(&resolved) {
                        return Err(format!(
                            "force removal would delete a configured source: {}",
                            path.display()
                        ));
                    }
                }
            }
        }
    }
    Ok(())
}

fn log(out: &mut impl Write, text: String) -> Result<()> {
    writeln!(out, "{text}").map_err(|e| e.to_string())
}

pub fn execute(
    entries: &[Entry],
    action: Action,
    force: bool,
    home: &Path,
    cwd: &Path,
    out: &mut impl Write,
) -> Result<bool> {
    if force && action != Action::Uninstall {
        return Err("-f is only supported by uninstall".into());
    }
    if force {
        validate_force(entries, home, cwd)?;
    }
    let view = display::Display::new(home, io::stdout().is_terminal());
    let mut healthy = true;
    for entry in entries {
        let group = view.group(&entry.group);
        let src = view.path(&entry.src, 31);
        let dest = view.path(&entry.dest, 36);
        let chain = view.chain(entry);
        if action != Action::Uninstall && !entry.src.try_exists().map_err(|e| e.to_string())? {
            return Err(format!("NO SRC    {group} {src}"));
        }
        let target = entry.via.as_ref().unwrap_or(&entry.src);
        match action {
            Action::Status => {
                let dest_ok = matches_link(&entry.dest, target);
                let via_ok = entry
                    .via
                    .as_ref()
                    .is_none_or(|v| matches_link(v, &entry.src));
                if dest_ok && via_ok {
                    log(out, format!("✅ OK        {chain}"))?;
                } else {
                    healthy = false;
                    if dest_ok {
                        log(
                            out,
                            format!("⚠️  NG        {chain} (via broken or unexpected)"),
                        )?;
                    } else if let Some(meta) = metadata(&entry.dest)? {
                        let reason = if meta.file_type().is_symlink() {
                            "unexpected link target"
                        } else {
                            "exists, not link"
                        };
                        log(out, format!("⚠️  NG        {group} {dest} ({reason})"))?;
                    } else {
                        log(out, format!("❌ MISSING   {group} {dest}"))?;
                    }
                }
            }
            Action::Install => {
                if let Some(via) = &entry.via {
                    if ensure_link(&entry.src, via)? == LinkResult::Exists {
                        log(
                            out,
                            format!(
                                "⚠️  Exists    {group} {} (manual resolve needed)",
                                view.path(via, 35)
                            ),
                        )?;
                    }
                }
                match ensure_link(target, &entry.dest)? {
                    LinkResult::Linked => log(out, format!("🔗 Linked    {chain}"))?,
                    LinkResult::Skip => {
                        log(out, format!("⏭️  Skip      {chain} (already linked)"))?
                    }
                    LinkResult::Exists => log(
                        out,
                        format!("⚠️  Exists    {group} {dest} (manual resolve needed)"),
                    )?,
                }
            }
            Action::Uninstall => {
                let mut removed_dest = false;
                for (link, expected) in std::iter::once((&entry.dest, target))
                    .chain(entry.via.iter().map(|v| (v, &entry.src)))
                {
                    if let Some(meta) = metadata(link)? {
                        if force || matches_link(link, expected) {
                            remove(link, &meta)?;
                            removed_dest |= link == &entry.dest;
                        }
                    }
                }
                if force {
                    log(out, format!("🗑️  Removed(-f) {chain}"))?;
                } else if removed_dest {
                    log(out, format!("🗑️  Removed   {chain}"))?;
                }
            }
        }
    }
    if action == Action::Status && healthy {
        log(out, display::BANNER.into())?;
    }
    Ok(healthy)
}

#[cfg(all(test, windows))]
mod windows_fallback_tests {
    use super::*;
    use tempfile::tempdir;

    fn fallback(target: &Path, link: &Path) {
        windows_link_result(target, link, Err(io::Error::from_raw_os_error(1314))).unwrap();
    }

    #[test]
    fn fallback_lifecycle_preserves_sources() {
        for directory in [false, true] {
            let tmp = tempdir().unwrap();
            let src = tmp.path().join("source");
            let payload = if directory {
                fs::create_dir(&src).unwrap();
                src.join("keep.txt")
            } else {
                src.clone()
            };
            fs::write(&payload, "keep").unwrap();
            let via = tmp.path().join("via");
            let dest = tmp.path().join("dest");
            fallback(&src, &via);
            fallback(&via, &dest);
            let entry = Entry {
                group: "test".into(),
                src: src.clone(),
                via: Some(via.clone()),
                dest: dest.clone(),
            };
            for action in [
                Action::Status,
                Action::Install,
                Action::Status,
                Action::Uninstall,
            ] {
                assert!(execute(
                    std::slice::from_ref(&entry),
                    action,
                    false,
                    tmp.path(),
                    tmp.path(),
                    &mut Vec::new()
                )
                .unwrap());
            }
            assert!(!dest.exists());
            assert!(!via.exists());
            assert_eq!(fs::read_to_string(payload).unwrap(), "keep");
        }
    }

    #[test]
    fn unrelated_file_and_replaced_source_are_preserved() {
        let tmp = tempdir().unwrap();
        let src = tmp.path().join("source");
        let dest = tmp.path().join("dest");
        fs::write(&src, "same content").unwrap();
        fs::write(&dest, "same content").unwrap();
        assert!(!matches_link(&dest, &src));
        assert!(!matches_link(&src, &src));
        fs::remove_file(&dest).unwrap();
        fallback(&src, &dest);
        fs::remove_file(&src).unwrap();
        fs::write(&src, "replacement").unwrap();
        let entry = Entry {
            group: "test".into(),
            src,
            via: None,
            dest: dest.clone(),
        };
        assert!(!execute(
            std::slice::from_ref(&entry),
            Action::Status,
            false,
            tmp.path(),
            tmp.path(),
            &mut Vec::new()
        )
        .unwrap());
        execute(
            &[entry],
            Action::Uninstall,
            false,
            tmp.path(),
            tmp.path(),
            &mut Vec::new(),
        )
        .unwrap();
        assert_eq!(fs::read_to_string(dest).unwrap(), "same content");
    }

    #[test]
    fn only_privilege_error_triggers_fallback() {
        let tmp = tempdir().unwrap();
        let src = tmp.path().join("source");
        let dest = tmp.path().join("dest");
        fs::write(&src, "keep").unwrap();
        let err =
            windows_link_result(&src, &dest, Err(io::Error::from_raw_os_error(5))).unwrap_err();
        assert_eq!(err.raw_os_error(), Some(5));
        assert!(!dest.exists());
        fs::write(&dest, "existing").unwrap();
        assert!(windows_link_result(&src, &dest, Err(io::Error::from_raw_os_error(1314))).is_err());
        assert_eq!(fs::read_to_string(dest).unwrap(), "existing");
    }

    #[test]
    fn removes_junction_only_even_when_target_is_missing() {
        let tmp = tempdir().unwrap();
        let src = tmp.path().join("source");
        fs::create_dir(&src).unwrap();
        let dest = tmp.path().join("dest");
        fallback(&src, &dest);
        let entry = Entry {
            group: "test".into(),
            src: src.clone(),
            via: None,
            dest: dest.clone(),
        };
        execute(
            std::slice::from_ref(&entry),
            Action::Uninstall,
            false,
            tmp.path(),
            tmp.path(),
            &mut Vec::new(),
        )
        .unwrap();
        assert!(src.is_dir());
        fallback(&src, &dest);
        fs::remove_dir(&src).unwrap();
        execute(
            &[entry],
            Action::Uninstall,
            false,
            tmp.path(),
            tmp.path(),
            &mut Vec::new(),
        )
        .unwrap();
        assert!(fs::symlink_metadata(dest).is_err());
    }
}
