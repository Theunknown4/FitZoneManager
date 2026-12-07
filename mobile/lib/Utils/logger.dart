import 'package:material_ui/material_ui.dart' show debugPrint;

class Logger {
  static void log(Object message) {
    final stackTrace = StackTrace.current.toString();
    final lines = stackTrace.split('\n');

    // Line 0 current method
    // Line 1 caller
    final callerLine = lines.length > 1 ? lines[1] : '';

    final fileName = _extractFileName(callerLine);
    debugPrint('($fileName) $message');
  }

  static String _extractFileName(String stackLine) {
    final regex = RegExp(r'\((.*?):\d+:\d+\)');
    final match = regex.firstMatch(stackLine);

    if (match != null) {
      final fullPath = match.group(1)!;
      return fullPath.split('/').last;
    }
    return 'unknown';
  }
}
