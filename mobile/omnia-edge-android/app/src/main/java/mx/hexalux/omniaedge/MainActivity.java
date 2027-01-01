package mx.hexalux.omniaedge;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.os.Bundle;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

public class MainActivity extends Activity {
    private static final String CLOUD_URL = "https://omniaclinical.hexalux.mx/dashboard";
    private WebView webView;

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        webView = new WebView(this);
        setContentView(webView);

        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setDatabaseEnabled(true);
        settings.setCacheMode(WebSettings.LOAD_DEFAULT);

        webView.setWebViewClient(new WebViewClient() {
            @Override
            public void onReceivedError(WebView view, WebResourceRequest req, WebResourceError err) {
                if (req.isForMainFrame()) {
                    view.loadDataWithBaseURL(
                        null,
                        "<html><body style='font-family:sans-serif;padding:32px;text-align:center;color:#0f172a;'>"
                            + "<h2>Omnia Clinical · Sin conexión</h2>"
                            + "<p>Verifica tu red Wi-Fi o datos móviles. Tus cambios pendientes se enviarán automáticamente al reconectar.</p>"
                            + "<button onclick='location.reload()' style='padding:12px 20px;border:none;border-radius:10px;background:#0f766e;color:#fff;font-weight:bold;'>Reintentar</button>"
                            + "</body></html>",
                        "text/html",
                        "UTF-8",
                        null
                    );
                }
            }
        });

        webView.loadUrl(CLOUD_URL);
    }

    @Override
    public void onBackPressed() {
        if (webView != null && webView.canGoBack()) {
            webView.goBack();
        } else {
            super.onBackPressed();
        }
    }
}
