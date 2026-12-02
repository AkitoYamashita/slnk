use slnk::{Action, Entry, Options, Os};
use std::{
    ffi::OsString,
    fs,
    path::{Path, PathBuf},
    process::{Command, Output},
};
use tempfile::TempDir;

fn run(entries: &[Entry], action: Action, force: bool, home: &Path) -> Result<bool, String> {
    slnk::execute(entries, action, force, home, home, &mut Vec::new())
}
fn entry(home: &Path, via: bool) -> Entry {
    Entry {
        group: "test".into(),
        src: home.join("source"),
        via: via.then(|| home.join("middle/link")),
        dest: home.join("output/link"),
    }
}
fn link(src: &Path, dst: &Path, directory: bool) {
    fs::create_dir_all(dst.parent().unwrap()).unwrap();
    #[cfg(unix)]
    {
        let _ = directory;
        std::os::unix::fs::symlink(src, dst).unwrap();
    }
    #[cfg(windows)]
    {
        let result = if directory {
            std::os::windows::fs::symlink_dir(src, dst)
        } else {
            std::os::windows::fs::symlink_file(src, dst)
        };
        result.expect("Windows symlink tests require Developer Mode or symlink privileges; tests are not silently skipped");
    }
}
fn cli(args: &[&str]) -> Output {
    Command::new(env!("CARGO_BIN_EXE_slnk"))
        .args(args)
        .output()
        .unwrap()
}

#[test]
fn os_overrides_are_field_specific_on_all_platforms() {
    let text = "g:\n  - src: ~/common\n    src@windows: ~/win\n    via: ~/middle\n    via@mac: ~/mac-middle\n    dest@windows: ~/win-dest\n    dest@mac: ~/mac-dest\n    dest@linux: ~/linux-dest\n";
    let home = Path::new("home");
    for (os, source, via, dest) in [
        (Os::Windows, "win", "middle", "win-dest"),
        (Os::Mac, "common", "mac-middle", "mac-dest"),
        (Os::Linux, "common", "middle", "linux-dest"),
    ] {
        let entries = slnk::parse_config(text, os, home, None).unwrap();
        assert_eq!(entries.len(), 1);
        assert_eq!(entries[0].src, home.join(source));
        assert_eq!(entries[0].via, Some(home.join(via)));
        assert_eq!(entries[0].dest, home.join(dest));
    }
    assert!(slnk::parse_config(text, Os::Unknown, home, None)
        .unwrap()
        .is_empty());
}

#[test]
fn null_and_false_overrides_fall_back_and_order_is_preserved() {
    let text = "z:\n - src: a\n   src@windows: null\n   dest: b\n   dest@windows: false\na:\n - src: c\n   dest: d\n";
    let e = slnk::parse_config(text, Os::Windows, Path::new("home"), None).unwrap();
    assert_eq!(
        e.iter().map(|e| e.group.as_str()).collect::<Vec<_>>(),
        ["z", "a"]
    );
    assert_eq!(e[0].src, Path::new("a"));
    assert_eq!(e[0].dest, Path::new("b"));
}

#[test]
fn config_validation_and_group_selection() {
    let home = Path::new("home");
    for text in [
        "[",
        "[]",
        "g: wrong",
        "g: [wrong]",
        "g: [{src: 12, dest: x}]",
        "g: [{src: x, dest: ''}]",
        "g: []\ng: []",
    ] {
        assert!(
            slnk::parse_config(text, Os::Linux, home, None).is_err(),
            "{text}"
        );
    }
    let text = "empty: null\ng: [{src: x, dest: y}]\nother: [{src: a, dest: b}]";
    assert_eq!(
        slnk::parse_config(text, Os::Linux, home, Some("g"))
            .unwrap()
            .len(),
        1
    );
    assert!(slnk::parse_config(text, Os::Linux, home, Some("absent")).is_err());
    assert!(slnk::parse_config(text, Os::Linux, home, Some("empty"))
        .unwrap()
        .is_empty());
}

#[test]
fn arguments_preserve_legacy_commands_and_reject_mistakes() {
    let parse = |s: &[&str]| Options::parse(s.iter().map(OsString::from));
    assert_eq!(parse(&[]).unwrap().action, Action::Status);
    let o = parse(&["--config", "a b.yaml", "uninstall", "-f", "bin"]).unwrap();
    assert!(o.force);
    assert_eq!(o.group.as_deref(), Some("bin"));
    assert_eq!(o.config, Some(PathBuf::from("a b.yaml")));
    for args in [
        vec!["install", "-f"],
        vec!["--config"],
        vec!["oops"],
        vec!["status", "a", "b"],
        vec!["--wat"],
        vec!["--config", "a", "--config", "b"],
    ] {
        assert!(parse(&args).is_err(), "{args:?}");
    }
}

#[test]
fn file_and_directory_links_round_trip_with_and_without_via() {
    for directory in [false, true] {
        for via in [false, true] {
            let tmp = TempDir::new().unwrap();
            let e = entry(tmp.path(), via);
            if directory {
                fs::create_dir(&e.src).unwrap();
                fs::write(e.src.join("keep"), "data").unwrap();
            } else {
                fs::write(&e.src, "data").unwrap();
            }
            let entries = [e.clone()];
            assert!(!run(&entries, Action::Status, false, tmp.path()).unwrap());
            assert!(run(&entries, Action::Install, false, tmp.path()).unwrap());
            assert!(run(&entries, Action::Install, false, tmp.path()).unwrap());
            assert!(run(&entries, Action::Status, false, tmp.path()).unwrap());
            assert_eq!(e.dest.is_dir(), directory);
            let data = if directory {
                e.dest.join("keep")
            } else {
                e.dest.clone()
            };
            assert_eq!(fs::read_to_string(data).unwrap(), "data");
            assert!(run(&entries, Action::Uninstall, false, tmp.path()).unwrap());
            assert!(fs::symlink_metadata(&e.dest).is_err());
            if let Some(v) = e.via {
                assert!(fs::symlink_metadata(v).is_err());
            }
            assert!(e.src.exists());
            assert!(run(&entries, Action::Uninstall, false, tmp.path()).unwrap());
        }
    }
}

#[test]
fn existing_files_and_directories_are_preserved() {
    for directory in [false, true] {
        let tmp = TempDir::new().unwrap();
        let e = entry(tmp.path(), false);
        fs::write(&e.src, "source").unwrap();
        fs::create_dir_all(e.dest.parent().unwrap()).unwrap();
        let data = if directory {
            fs::create_dir(&e.dest).unwrap();
            e.dest.join("keep")
        } else {
            e.dest.clone()
        };
        fs::write(&data, "original").unwrap();
        for action in [Action::Install, Action::Uninstall] {
            run(std::slice::from_ref(&e), action, false, tmp.path()).unwrap();
        }
        assert_eq!(fs::read_to_string(&data).unwrap(), "original");
        assert!(!run(std::slice::from_ref(&e), Action::Status, false, tmp.path()).unwrap());
        run(
            std::slice::from_ref(&e),
            Action::Uninstall,
            true,
            tmp.path(),
        )
        .unwrap();
        assert!(!e.dest.exists());
        assert!(e.src.exists());
    }
}

#[test]
fn foreign_and_dangling_links_are_never_overwritten_or_removed() {
    for directory in [false, true] {
        let tmp = TempDir::new().unwrap();
        let e = entry(tmp.path(), false);
        fs::write(&e.src, "source").unwrap();
        let foreign = tmp.path().join("foreign");
        if directory {
            fs::create_dir(&foreign).unwrap();
        } else {
            fs::write(&foreign, "foreign").unwrap();
        }
        link(&foreign, &e.dest, directory);
        if directory {
            fs::remove_dir(&foreign).unwrap();
        } else {
            fs::remove_file(&foreign).unwrap();
        }
        for action in [Action::Install, Action::Uninstall] {
            run(std::slice::from_ref(&e), action, false, tmp.path()).unwrap();
        }
        assert_eq!(fs::read_link(&e.dest).unwrap(), foreign);
        assert!(!run(std::slice::from_ref(&e), Action::Status, false, tmp.path()).unwrap());
        run(
            std::slice::from_ref(&e),
            Action::Uninstall,
            true,
            tmp.path(),
        )
        .unwrap();
        assert!(fs::symlink_metadata(&e.dest).is_err());
    }
}

#[test]
fn uninstall_owned_dangling_links_when_source_is_missing() {
    for directory in [false, true] {
        let tmp = TempDir::new().unwrap();
        let e = entry(tmp.path(), true);
        if directory {
            fs::create_dir(&e.src).unwrap();
        } else {
            fs::write(&e.src, "data").unwrap();
        }
        run(std::slice::from_ref(&e), Action::Install, false, tmp.path()).unwrap();
        if directory {
            fs::remove_dir(&e.src).unwrap();
        } else {
            fs::remove_file(&e.src).unwrap();
        }
        assert!(run(std::slice::from_ref(&e), Action::Status, false, tmp.path()).is_err());
        run(
            std::slice::from_ref(&e),
            Action::Uninstall,
            false,
            tmp.path(),
        )
        .unwrap();
        assert!(fs::symlink_metadata(&e.dest).is_err());
        assert!(fs::symlink_metadata(e.via.unwrap()).is_err());
    }
}

#[test]
fn force_removes_directory_link_not_its_contents() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), true);
    fs::create_dir(&e.src).unwrap();
    fs::write(e.src.join("keep"), "safe").unwrap();
    run(std::slice::from_ref(&e), Action::Install, false, tmp.path()).unwrap();
    run(
        std::slice::from_ref(&e),
        Action::Uninstall,
        true,
        tmp.path(),
    )
    .unwrap();
    assert_eq!(fs::read_to_string(e.src.join("keep")).unwrap(), "safe");
}

#[test]
fn missing_source_does_not_create_links() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), true);
    assert!(run(std::slice::from_ref(&e), Action::Install, false, tmp.path()).is_err());
    assert!(fs::symlink_metadata(e.dest).is_err());
    assert!(fs::symlink_metadata(e.via.unwrap()).is_err());
}

#[test]
fn broken_or_foreign_via_is_reported_and_preserved() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), true);
    fs::write(&e.src, "source").unwrap();
    link(&tmp.path().join("missing"), e.via.as_ref().unwrap(), false);
    run(std::slice::from_ref(&e), Action::Install, false, tmp.path()).unwrap();
    assert!(!run(std::slice::from_ref(&e), Action::Status, false, tmp.path()).unwrap());
    run(
        std::slice::from_ref(&e),
        Action::Uninstall,
        false,
        tmp.path(),
    )
    .unwrap();
    assert!(fs::symlink_metadata(e.via.unwrap()).is_ok());
}

#[test]
fn force_rejects_home_root_and_source_ancestor_before_deleting_anything() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), false);
    fs::write(&e.src, "safe").unwrap();
    for dest in [
        tmp.path().to_path_buf(),
        e.src.clone(),
        tmp.path().join("output/.."),
        tmp.path().ancestors().last().unwrap().to_path_buf(),
    ] {
        let unsafe_entry = Entry { dest, ..e.clone() };
        assert!(run(&[unsafe_entry], Action::Uninstall, true, tmp.path()).is_err());
        assert_eq!(fs::read_to_string(&e.src).unwrap(), "safe");
    }
}

#[test]
fn spaces_unicode_and_shell_metacharacters_are_literal_paths() {
    let tmp = TempDir::new().unwrap();
    let e = Entry {
        group: "日本語".into(),
        src: tmp.path().join("元 & ' $ source"),
        via: Some(tmp.path().join("中 間")),
        dest: tmp.path().join("先 & ' $ destination"),
    };
    fs::write(&e.src, "data").unwrap();
    run(std::slice::from_ref(&e), Action::Install, false, tmp.path()).unwrap();
    assert!(run(std::slice::from_ref(&e), Action::Status, false, tmp.path()).unwrap());
    run(&[e], Action::Uninstall, false, tmp.path()).unwrap();
}

#[test]
fn cli_exit_codes_help_and_explicit_config_from_another_directory() {
    assert!(cli(&["--help"]).status.success());
    assert!(!cli(&["invalid"]).status.success());
    assert!(!cli(&["--config"]).status.success());
    let tmp = TempDir::new().unwrap();
    fs::write(tmp.path().join("source"), "data").unwrap();
    let config = tmp.path().join("config.yaml");
    fs::write(&config, "g:\n - src: source\n   dest: link\n").unwrap();
    let invoke = |action: &str| {
        Command::new(env!("CARGO_BIN_EXE_slnk"))
            .current_dir(tmp.path())
            .args(["--config"])
            .arg(&config)
            .arg(action)
            .output()
            .unwrap()
    };
    assert!(!invoke("status").status.success());
    assert!(invoke("install").status.success());
    assert!(invoke("status").status.success());
    assert!(invoke("uninstall").status.success());
    assert_eq!(
        fs::read_to_string(tmp.path().join("source")).unwrap(),
        "data"
    );
    assert!(!Command::new(env!("CARGO_BIN_EXE_slnk"))
        .arg("--config")
        .arg(&config)
        .args(["status", "missing-group"])
        .output()
        .unwrap()
        .status
        .success());
}

#[test]
fn default_config_is_current_directory_slnk_yaml() {
    let tmp = TempDir::new().unwrap();
    let home = TempDir::new().unwrap();
    fs::write(tmp.path().join("slnk.yaml"), "empty: []").unwrap();
    let result = Command::new(env!("CARGO_BIN_EXE_slnk"))
        .env("HOME", home.path())
        .env("USERPROFILE", home.path())
        .current_dir(tmp.path())
        .output()
        .unwrap();
    assert!(
        result.status.success(),
        "{}",
        String::from_utf8_lossy(&result.stderr)
    );
    assert!(String::from_utf8_lossy(&result.stdout).contains("/ ___||"));
}

#[cfg(windows)]
#[test]
fn git_bash_drive_paths_expand_on_windows() {
    assert_eq!(
        slnk::expand_path("/c/Users/test/file", Path::new("C:/Users/test")),
        Path::new("C:/Users/test/file")
    );
}

#[test]
fn public_example_parses_for_every_supported_os() {
    // 公開サンプルの設定解決だけを検査し、実ユーザーのパスには触れない。
    let text = include_str!("../examples/slnk.yaml");
    for os in [Os::Windows, Os::Mac, Os::Linux] {
        let entries = slnk::parse_config(text, os, Path::new("home"), None).unwrap();
        let dotfiles = entries.iter().find(|e| e.group == "dotfiles").unwrap();
        assert_eq!(dotfiles.src, Path::new("home/dotfiles/gitconfig"));
        assert_eq!(dotfiles.dest, Path::new("home/.gitconfig"));
        let settings = entries.iter().find(|e| e.group == "settings").unwrap();
        let dest = match os {
            Os::Windows => "home/AppData/Roaming/ExampleApp/settings.json",
            Os::Mac => "home/Library/Application Support/ExampleApp/settings.json",
            Os::Linux => "home/.config/example-app/settings.json",
            Os::Unknown => unreachable!(),
        };
        assert_eq!(settings.dest, Path::new(dest));
        assert_eq!(
            entries.iter().filter(|e| e.group == "linux").count(),
            usize::from(os == Os::Linux)
        );
    }
}
#[test]
fn yaml_anchors_and_merge_keys_are_supported() {
    let text = "g:\n - &base {src: original, dest: first}\n - {<<: *base, dest: second}\n";
    let entries = slnk::parse_config(text, Os::Linux, Path::new("home"), None).unwrap();
    assert_eq!(entries.len(), 2);
    assert_eq!(entries[1].src, Path::new("original"));
    assert_eq!(entries[1].dest, Path::new("second"));
}

#[test]
fn help_can_also_be_a_group_name() {
    let o = Options::parse(["status", "help"].map(OsString::from)).unwrap();
    assert!(!o.help);
    assert_eq!(o.group.as_deref(), Some("help"));
}

#[test]
fn force_validation_happens_before_any_removal() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), false);
    fs::write(&e.src, "source").unwrap();
    fs::create_dir_all(e.dest.parent().unwrap()).unwrap();
    fs::write(&e.dest, "preserve").unwrap();
    let bad = Entry {
        dest: e.src.clone(),
        ..e.clone()
    };
    assert!(run(&[e.clone(), bad], Action::Uninstall, true, tmp.path()).is_err());
    assert_eq!(fs::read_to_string(&e.dest).unwrap(), "preserve");
}

#[test]
fn install_preserves_an_existing_via_file() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), true);
    fs::write(&e.src, "source").unwrap();
    let via = e.via.as_ref().unwrap();
    fs::create_dir_all(via.parent().unwrap()).unwrap();
    fs::write(via, "preserve").unwrap();
    run(std::slice::from_ref(&e), Action::Install, false, tmp.path()).unwrap();
    assert_eq!(fs::read_to_string(via).unwrap(), "preserve");
    assert!(!run(std::slice::from_ref(&e), Action::Status, false, tmp.path()).unwrap());
    run(
        std::slice::from_ref(&e),
        Action::Uninstall,
        false,
        tmp.path(),
    )
    .unwrap();
    assert_eq!(fs::read_to_string(via).unwrap(), "preserve");
}

#[test]
fn explicit_config_overrides_default_and_missing_local_config_fails() {
    let cwd = TempDir::new().unwrap();
    let home = TempDir::new().unwrap();
    fs::write(home.path().join("slnk.yaml"), "empty: []").unwrap();
    let invoke = |config: Option<&Path>| {
        let mut command = Command::new(env!("CARGO_BIN_EXE_slnk"));
        command
            .current_dir(cwd.path())
            .env("HOME", home.path())
            .env("USERPROFILE", home.path());
        if let Some(path) = config {
            command.arg("--config").arg(path);
        }
        command.output().unwrap()
    };
    // ホームに設定があっても、カレントに無ければ暗黙に探索しない。
    assert!(!invoke(None).status.success());
    fs::write(cwd.path().join("slnk.yaml"), "invalid: [").unwrap();
    // 不正な既定設定があっても、明示した設定だけを読む。
    assert!(invoke(Some(&home.path().join("slnk.yaml")))
        .status
        .success());
    assert!(!invoke(Some(&cwd.path().join("missing.yaml")))
        .status
        .success());
}

#[test]
fn version_works_without_configuration_and_version_group_is_preserved() {
    let tmp = TempDir::new().unwrap();
    for arg in ["version", "--version", "-V"] {
        let output = Command::new(env!("CARGO_BIN_EXE_slnk"))
            .current_dir(tmp.path())
            .arg(arg)
            .output()
            .unwrap();
        assert!(output.status.success());
        assert_eq!(
            String::from_utf8(output.stdout).unwrap().trim(),
            format!("slnk {}", env!("CARGO_PKG_VERSION"))
        );
    }
    let options = Options::parse(["status", "version"].map(OsString::from)).unwrap();
    assert!(!options.version);
    assert_eq!(options.group.as_deref(), Some("version"));
}

#[test]
fn original_style_output_and_success_only_banner() {
    let tmp = TempDir::new().unwrap();
    let e = entry(tmp.path(), true);
    fs::write(&e.src, "data").unwrap();
    let render = |action| {
        let mut output = Vec::new();
        let ok = slnk::execute(
            std::slice::from_ref(&e),
            action,
            false,
            tmp.path(),
            tmp.path(),
            &mut output,
        )
        .unwrap();
        (ok, String::from_utf8(output).unwrap())
    };
    let (ok, missing) = render(Action::Status);
    assert!(!ok);
    assert!(missing.contains("❌ MISSING"));
    assert!(!missing.contains("/ ___||"));
    let (_, installed) = render(Action::Install);
    assert_eq!(installed.lines().count(), 1);
    assert!(installed.contains("🔗 Linked"));
    assert!(installed.contains("~/output/link -> ~/middle/link -> ~/source"));
    assert!(render(Action::Install).1.contains("⏭️  Skip"));
    let (ok, status) = render(Action::Status);
    assert!(ok);
    assert!(status.contains("✅ OK"));
    assert!(status.contains("/ ___||"));
    assert!(!status.contains('\x1b'));
    let (_, removed) = render(Action::Uninstall);
    assert!(removed.contains("🗑️  Removed"));
    assert_eq!(removed.lines().count(), 1);
}
