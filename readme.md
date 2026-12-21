# linkctl
A utility for managing systemd-networkd virtual interfaces.

```
linkctl is a tool for managing systemd-networkd virtual interfaces

Usage:
    linkctl [-h] [-version] [COMMAND [arguments]]

Options:
    -h          show this help
    -version    print version information

Commands:
    list        list netdev links (default)
    enable      enable a netdev link
    disable     disable a netdev link
    rename      rename a netdev link
```

## Examples
List all enabled and available netdev links.
``` bash
# linkctl list [-a] [-t]
$ linkctl list -a
NAME            TYPE            STATUS          DESCRIPTION
othernet        vlan            user-defined
test.300        vlan            enabled         Default TEST network
test.301        vlan            enabled         Accessory TEST network
test.302        vlan            disabled
test.310        vlan            disabled        System TEST network
test.555        vlan            enabled
test.600        vlan            disabled
testroot        vlan            disabled
```

Enable a link
``` bash
# linkctl enable LINK
$ sudo linkctl enable test.300
```

Rename a link
``` bash
# linkctl rename LINK [NEWNAME]
$ sudo linkctl rename test.600 lan
```
