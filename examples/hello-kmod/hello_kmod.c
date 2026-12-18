// SPDX-License-Identifier: GPL-2.0
/*
 * Minimal reference Linux kernel module verified across Linux 3.10 (CentOS 7.9)
 * through Linux 6.12+ (Ubuntu 24.04, Raspberry Pi ARM64, NVIDIA Jetson Thor SBSA).
 */
#include <linux/init.h>
#include <linux/kernel.h>
#include <linux/module.h>

static int __init hello_kmod_init(void)
{
	pr_info("hello_kmod: loaded (built & verified by kmod-matrix-ci)\n");
	return 0;
}

static void __exit hello_kmod_exit(void)
{
	pr_info("hello_kmod: unloaded cleanly\n");
}

module_init(hello_kmod_init);
module_exit(hello_kmod_exit);

MODULE_LICENSE("GPL");
MODULE_AUTHOR("dong bai");
MODULE_DESCRIPTION("Reference cross-distro & ARM64 kernel module for kmod-matrix-ci");
MODULE_VERSION("0.1.0");
