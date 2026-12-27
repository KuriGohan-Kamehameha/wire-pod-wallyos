package com.bornaradusin.wirepod;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.net.wifi.WifiManager;
import android.os.Build;
import android.os.IBinder;
import android.os.PowerManager;

// Keeps wire-pod running in the background, with the notification Android requires for that.
public class PodService extends Service {
	private static final String CHANNEL = "running";
	private PowerManager.WakeLock wake;
	private WifiManager.WifiLock wifi;

	@Override
	public void onCreate() {
		super.onCreate();
		Notification.Builder b;
		if (Build.VERSION.SDK_INT >= 26) {
			NotificationChannel c = new NotificationChannel(CHANNEL, "wire-pod is running", NotificationManager.IMPORTANCE_LOW);
			((NotificationManager) getSystemService(NOTIFICATION_SERVICE)).createNotificationChannel(c);
			b = new Notification.Builder(this, CHANNEL);
		} else {
			b = new Notification.Builder(this);
		}
		PendingIntent open = PendingIntent.getActivity(this, 0, new Intent(this, PodActivity.class), PendingIntent.FLAG_IMMUTABLE);
		Notification n = b.setSmallIcon(R.drawable.ic_pod)
				.setContentTitle("wire-pod is running")
				.setContentText("Your robot can understand you while this is on.")
				.setContentIntent(open)
				.setOngoing(true)
				.build();
		if (Build.VERSION.SDK_INT >= 34) {
			startForeground(1, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE);
		} else {
			startForeground(1, n);
		}
		wake = ((PowerManager) getSystemService(POWER_SERVICE)).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "wirepod:server");
		wake.acquire();
		wifi = ((WifiManager) getApplicationContext().getSystemService(WIFI_SERVICE)).createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, "wirepod:server");
		wifi.acquire();
	}

	@Override
	public int onStartCommand(Intent intent, int flags, int id) {
		return START_NOT_STICKY; // the server lives in the window's process, so the service alone is no use
	}

	// swiping the app away stops wire-pod completely, so it starts cleanly the next time
	@Override
	public void onTaskRemoved(Intent root) {
		stopSelf();
		android.os.Process.killProcess(android.os.Process.myPid());
	}

	@Override
	public void onDestroy() {
		if (wake != null && wake.isHeld()) wake.release();
		if (wifi != null && wifi.isHeld()) wifi.release();
		super.onDestroy();
	}

	@Override
	public IBinder onBind(Intent intent) {
		return null;
	}
}
