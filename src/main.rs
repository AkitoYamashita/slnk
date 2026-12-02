use std::{env, fs, path::PathBuf, process::ExitCode};

fn main() -> ExitCode {
    match run() {
        Ok(true) => ExitCode::SUCCESS,
        Ok(false) => ExitCode::FAILURE,
        Err(error) => {
            eprintln!("❌ {error}");
            ExitCode::FAILURE
        }
    }
}

fn run() -> Result<bool, String> {
    let options = slnk::Options::parse(env::args_os().skip(1))?;
    if options.version {
        println!("slnk {}", env!("CARGO_PKG_VERSION"));
        return Ok(true);
    }
    if options.help {
        println!(
            "Usage: slnk [status|install|uninstall] [-f] [group] [--config PATH]\n\
                  Version: slnk version / slnk --version / slnk -V\n\
                  Default config: ./slnk.yaml (current working directory)\n\
                  Group omitted: all groups. -f: uninstall only (deletes existing data).\n\
                  OS overrides: src@windows / via@mac / dest@linux\n\
                  Relative paths are resolved from the current working directory."
        );
        return Ok(true);
    }
    let home = slnk::home_dir()?;
    let config = options.config.unwrap_or_else(|| PathBuf::from("slnk.yaml"));
    let config = config
        .to_str()
        .map(|s| slnk::expand_path(s, &home))
        .unwrap_or(config);
    let contents = fs::read_to_string(&config)
        .map_err(|e| format!("cannot read config {}: {e}", config.display()))?;
    let entries = slnk::parse_config(
        &contents,
        slnk::Os::current(),
        &home,
        options.group.as_deref(),
    )?;
    let cwd: PathBuf = env::current_dir().map_err(|e| e.to_string())?;
    slnk::execute(
        &entries,
        options.action,
        options.force,
        &home,
        &cwd,
        &mut std::io::stdout(),
    )
}
