import 'package:material_ui/material_ui.dart';
import 'package:fit_zone_manager/AI-WebSample/app_shell.dart';
import 'package:fit_zone_manager/AI-WebSample/pages/new_workout.dart';
import 'package:fit_zone_manager/AI-WebSample/pages/unknown_route.dart';

enum AppRoute {
  home('/'),
  workouts('/workouts'),
  profile('/profile'),
  newWorkout('/new-workout');

  const AppRoute(this.path);
  final String path;
}

class AppRouter {
  static Route<void> onGenerateRoute(RouteSettings settings) {
    final page = switch (settings.name) {
      '/' => const AppShell(selectedIndex: 0),
      '/workouts' => const AppShell(selectedIndex: 1),
      '/profile' => const AppShell(selectedIndex: 2),
      '/new-workout' => const NewWorkoutPage(),
      _ => const UnknownRoutePage(),
    };
    return MaterialPageRoute<void>(settings: settings, builder: (_) => page);
  }
}
