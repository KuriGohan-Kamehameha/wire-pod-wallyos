package com.bornaradusin.wirepod;

import android.Manifest;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.PowerManager;
import android.provider.Settings;
import org.golang.app.GoNativeActivity;

// The app's window. wire-pod itself is Go code in this process; PodService keeps the process running
// while the window is in the background.
public class PodActivity extends GoNativeActivity {
	private static final int ASK_NOTIFICATIONS = 100;

	@Override
	public void onCreate(Bundle state) {
		super.onCreate(state);
		Intent service = new Intent(this, PodService.class);
		if (Build.VERSION.SDK_INT >= 26) {
			startForegroundService(service);
		} else {
			startService(service);
		}
		if (Build.VERSION.SDK_INT >= 33
				&& checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
			requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, ASK_NOTIFICATIONS);
		} else {
			askBattery();
		}
	}

	@Override
	public void onRequestPermissionsResult(int code, String[] permissions, int[] results) {
		super.onRequestPermissionsResult(code, permissions, results);
		if (code == ASK_NOTIFICATIONS) {
			askBattery();
		}
	}

	// without this Android cuts the network while the screen is off
	private void askBattery() {
		PowerManager pm = (PowerManager) getSystemService(POWER_SERVICE);
		if (pm.isIgnoringBatteryOptimizations(getPackageName())) {
			return;
		}
		try {
			startActivity(new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:" + getPackageName())));
		} catch (ActivityNotFoundException e) {
			// this phone has no such screen
		}
	}

	// wire-pod's page needs Chrome: only there can it use Bluetooth to pair the robot
	@Override
	public void startActivity(Intent intent) {
		Uri u = intent.getData();
		if (Intent.ACTION_VIEW.equals(intent.getAction()) && u != null && "localhost".equals(u.getHost())) {
			Intent chrome = new Intent(intent).setPackage("com.android.chrome");
			try {
				super.startActivity(chrome);
				return;
			} catch (ActivityNotFoundException e) {
				// no Chrome: the default browser
			}
		}
		super.startActivity(intent);
	}

	// Back leaves wire-pod running
	@Override
	public void onBackPressed() {
		moveTaskToBack(true);
	}
}
