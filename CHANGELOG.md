# Changelog

## [1.2.0](https://github.com/soerenschneider/ssh-aegis/compare/v1.1.0...v1.2.0) (2026-12-03)


### Features

* **config:** validate config strictly ([7d3f436](https://github.com/soerenschneider/ssh-aegis/commit/7d3f4368e18218adaa520134d2e5342422f984f8))
* **ssh:** reconcile every check and roll back failed restarts ([1013811](https://github.com/soerenschneider/ssh-aegis/commit/10138110b3e3fbe78c219f9d7d46de3c84153001))
* **ssh:** write sshd config atomically and validate it ([d42aa02](https://github.com/soerenschneider/ssh-aegis/commit/d42aa021e075d12498b373c0a60be7e4075f4206))


### Bug Fixes

* log metrics write errors once ([3b07fbc](https://github.com/soerenschneider/ssh-aegis/commit/3b07fbcdabdbd2d80d383b248cdc96027ad47f23))
* **metrics:** return errors instead of exiting ([635c0fe](https://github.com/soerenschneider/ssh-aegis/commit/635c0fe7f9a36cd681303e9374785945ce30f118))
* **ssh:** parse ListenAddress like sshd ([ec05b65](https://github.com/soerenschneider/ssh-aegis/commit/ec05b65eaff92c90007fc06f665a5c2206ff8c2b))
* **status:** treat wg exec failures as unknown ([74eb899](https://github.com/soerenschneider/ssh-aegis/commit/74eb899a90e9f900861478c81e4f962961ce0222))
* **systemd:** check unit load state and add timeouts ([175c545](https://github.com/soerenschneider/ssh-aegis/commit/175c545bb3024b75580a34408aac702e7b7cced8))
* use configured ssh service name ([023c8a7](https://github.com/soerenschneider/ssh-aegis/commit/023c8a7f9b3a51f510fbf974c66f59cf7a5c2087))

## [1.1.0](https://github.com/soerenschneider/ssh-aegis/compare/v1.0.2...v1.1.0) (2025-04-18)


### Features

* add metric that holds version info ([1d11bec](https://github.com/soerenschneider/ssh-aegis/commit/1d11bec24a79516789e1aa76620f430335e42ea3))


### Bug Fixes

* **deps:** bump golang from 1.24.1 to 1.24.2 ([83fb6d9](https://github.com/soerenschneider/ssh-aegis/commit/83fb6d9becb04ec5ef6af326bf6ef08a06264785))
* **deps:** bump golang from 1.24.1 to 1.24.2 ([2aa2269](https://github.com/soerenschneider/ssh-aegis/commit/2aa2269f3502a773d6530c2eddbe6a3145187e4e))

## [1.0.2](https://github.com/soerenschneider/ssh-aegis/compare/v1.0.1...v1.0.2) (2025-03-24)


### Bug Fixes

* validate wireguard interface name and sshd service name ([71a41ab](https://github.com/soerenschneider/ssh-aegis/commit/71a41ab2f26a2c73aa3ad59a8b26f88e532d654b))

## [1.0.1](https://github.com/soerenschneider/ssh-aegis/compare/v1.0.0...v1.0.1) (2025-03-23)


### Bug Fixes

* respect -debug flag ([0676436](https://github.com/soerenschneider/ssh-aegis/commit/06764368fffe0850fee9dc1fe4dd45e3910a1761))

## 1.0.0 (2025-03-23)


### Miscellaneous Chores

* release 1.0.0 ([805d55b](https://github.com/soerenschneider/ssh-aegis/commit/805d55b0e053fb6d345f7dad05b59e2985f53662))

## 1.0.0 (2025-03-23)


### Bug Fixes

* check size of arrays for configured addresses ([6499b00](https://github.com/soerenschneider/ssh-aegis/commit/6499b00d9847b3a9312a94e42ee8383468bfcddb))
