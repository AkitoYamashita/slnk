use crate::Entry;
use std::path::Path;

// 表示だけを短縮・着色し、ファイル操作で使うパスは変えない。
pub(crate) struct Display<'a> {
    home: &'a Path,
    color: bool,
}
impl<'a> Display<'a> {
    pub(crate) fn new(home: &'a Path, color: bool) -> Self {
        Self { home, color }
    }
    fn paint(&self, text: String, code: u8) -> String {
        if self.color {
            format!("\x1b[{code}m{text}\x1b[0m")
        } else {
            text
        }
    }
    pub(crate) fn group(&self, group: &str) -> String {
        self.paint(format!("{:<16}", format!("[{group}]")), 90)
    }
    pub(crate) fn path(&self, path: &Path, color: u8) -> String {
        let text = match path.strip_prefix(self.home) {
            Ok(rest) if !rest.as_os_str().is_empty() => {
                format!("~/{}", rest.to_string_lossy().replace('\\', "/"))
            }
            _ => path.to_string_lossy().into_owned(),
        };
        self.paint(text, color)
    }
    pub(crate) fn chain(&self, entry: &Entry) -> String {
        let mut chain = format!(
            "{} {}",
            self.group(&entry.group),
            self.path(&entry.dest, 36)
        );
        if let Some(via) = &entry.via {
            chain.push_str(&format!(" -> {}", self.path(via, 35)));
        }
        chain.push_str(&format!(" -> {}", self.path(&entry.src, 31)));
        chain
    }
}

pub(crate) const BANNER: &str = r"
  ____  _     _   _ _  __    ___  _  __
 / ___|| |   | \ | | |/ /   / _ \| |/ /
 \___ \| |   |  \| | ' /   | | | | ' /
  ___) | |___| |\  | . \   | |_| | . \
 |____/|_____|_| \_|_|\_\   \___/|_|\_\
";

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn display_has_original_colors_and_short_paths() {
        let home = Path::new("/home/test");
        let e = Entry {
            group: "editor".into(),
            src: home.join("source"),
            via: Some(home.join("middle")),
            dest: home.join("dest"),
        };
        let plain = Display::new(home, false).chain(&e);
        assert_eq!(plain, "[editor]         ~/dest -> ~/middle -> ~/source");
        let colored = Display::new(home, true).chain(&e);
        for fragment in [
            "\x1b[90m[editor]",
            "\x1b[36m~/dest",
            "\x1b[35m~/middle",
            "\x1b[31m~/source",
        ] {
            assert!(colored.contains(fragment));
        }
        assert!(!plain.contains('\x1b'));
        assert!(!Display::new(home, false)
            .path(Path::new("/home/testing/file"), 31)
            .starts_with("~/"));
    }
}
