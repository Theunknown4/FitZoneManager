import 'package:material_ui/material_ui.dart';
import 'package:fit_zone_manager/AI-WebSample/app_router.dart';

void main() => runApp(const FitZoneApp());

class FitZoneApp extends StatelessWidget {
  const FitZoneApp({super.key});

  @override
  Widget build(BuildContext context) => MaterialApp(
    debugShowCheckedModeBanner: false,
    title: 'FitZone',
    theme: ThemeData(
      colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xff146C94)),
      useMaterial3: true,
    ),
    initialRoute: AppRoute.home.path,
    onGenerateRoute: AppRouter.onGenerateRoute,
  );
}
